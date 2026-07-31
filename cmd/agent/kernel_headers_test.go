package main

import (
	"strings"
	"testing"
)

// These tests do not run in parallel on purpose: runCommand is a package-level
// DI seam, and swapping it concurrently would race with any other test that
// stubs it.

func TestKernelHeadersPackage_PinsToTheRunningKernel(t *testing.T) {
	// The pinned package is what DKMS builds against. Proxmox ships its own
	// kernel series under a different package prefix, and getting that wrong is
	// the difference between a build and a "no kernel headers found".
	cases := []struct{ kernel, want string }{
		{"7.0.14-5-pve", "proxmox-headers-7.0.14-5-pve"},
		{"6.8.0-45-generic", "linux-headers-6.8.0-45-generic"},
		{"6.1.0-23-cloud-amd64", "linux-headers-6.1.0-23-cloud-amd64"},
		{"6.1.0-23-arm64", "linux-headers-6.1.0-23-arm64"},
	}
	for _, tc := range cases {
		if got := kernelHeadersPackage(tc.kernel); got != tc.want {
			t.Errorf("kernelHeadersPackage(%q) = %q, want %q", tc.kernel, got, tc.want)
		}
	}
}

func TestKernelHeadersMetaPackage_ProxmoxWinsOverEverythingElse(t *testing.T) {
	// The metapackage is what makes FUTURE kernels arrive with headers, which is
	// what stops the failure from recurring after every kernel upgrade. On
	// Proxmox it must be proxmox-default-headers regardless of the OS id, since
	// a Proxmox host identifies as Debian.
	if got := kernelHeadersMetaPackage("7.0.14-5-pve", "amd64"); got != "proxmox-default-headers" {
		t.Errorf("pve metapackage = %q, want proxmox-default-headers", got)
	}
}

func TestKernelHeadersMetaPackage_FallsBackToTheArchPackage(t *testing.T) {
	// On a non-Proxmox, non-Ubuntu system the per-architecture metapackage is
	// the right one, and an unknown architecture must not produce a package name
	// with an empty suffix.
	got := kernelHeadersMetaPackage("6.1.0-23-arm64", "arm64")
	if got != "linux-headers-arm64" && got != "linux-headers-generic" {
		t.Errorf("metapackage = %q, want the arch or generic metapackage", got)
	}

	got = kernelHeadersMetaPackage("6.1.0-23-amd64", "")
	if strings.HasSuffix(got, "-") || got == "linux-headers-" {
		t.Errorf("empty architecture produced an invalid package name %q", got)
	}
}

func TestContainerDKMSHostCommands_TargetTheHostAndKeepTools(t *testing.T) {
	orig := runCommand
	defer func() { runCommand = orig }()
	runCommand = func(name string, args ...string) (string, error) {
		if name == "dpkg" {
			return "amd64\n", nil
		}
		return "", nil
	}

	cmds := containerDKMSHostCommands("7.0.14-5-pve", []string{"amneziawg-dkms"})
	joined := strings.Join(cmds, "\n")

	// The pinned headers and the metapackage must both appear: one fixes the
	// build now, the other stops it breaking again on the next kernel.
	if !strings.Contains(joined, "proxmox-headers-7.0.14-5-pve") {
		t.Error("host commands omit the pinned headers for the running kernel")
	}
	if !strings.Contains(joined, "proxmox-default-headers") {
		t.Error("host commands omit the metapackage, so the next kernel would break again")
	}
	// The build has to be pinned to the kernel the container reported, not
	// whatever the host happens to boot later.
	if !strings.Contains(joined, "dkms autoinstall -k 7.0.14-5-pve") {
		t.Error("host commands do not pin the dkms build to the reported kernel")
	}
	// Removing the stray package must not take the userspace tools with it --
	// the container needs awg/awg-quick to keep working.
	if !strings.Contains(joined, "apt-get remove -y amneziawg-dkms") {
		t.Error("host commands do not remove the stray package")
	}
	if strings.Contains(joined, "amneziawg-tools") {
		t.Error("host commands must never remove the userspace tools")
	}
}

func TestContainerDKMSHostCommands_NoStrayPackagesSkipsTheRemoval(t *testing.T) {
	orig := runCommand
	defer func() { runCommand = orig }()
	runCommand = func(string, ...string) (string, error) { return "amd64\n", nil }

	joined := strings.Join(containerDKMSHostCommands("6.8.0-45-generic", nil), "\n")
	if strings.Contains(joined, "apt-get remove") {
		t.Error("with no stray packages there is nothing to remove")
	}
	if !strings.Contains(joined, "linux-headers-6.8.0-45-generic") {
		t.Error("host commands still have to name the pinned headers")
	}
}

func TestDetectContainerDKMSFinding_NilOnAHost(t *testing.T) {
	orig := runCommand
	defer func() { runCommand = orig }()
	// systemd-detect-virt reporting "none" means bare metal or a VM: the agent
	// owns its kernel there and the whole finding does not apply.
	runCommand = func(name string, args ...string) (string, error) {
		if name == "systemd-detect-virt" {
			return "none\n", nil
		}
		return "", nil
	}
	if f := detectContainerDKMSFinding(); f != nil {
		t.Errorf("host must produce no finding, got %+v", f)
	}
}

func TestDetectContainerDKMSFinding_NilWhenContainerHasNoDKMSPackage(t *testing.T) {
	orig := runCommand
	defer func() { runCommand = orig }()
	// A container without the packages is the healthy case -- our install path
	// deliberately skips them there, so there is nothing to report.
	runCommand = func(name string, args ...string) (string, error) {
		switch name {
		case "systemd-detect-virt":
			return "lxc\n", nil
		case "dpkg-query":
			return "", errDKMSPackageAbsent
		}
		return "", nil
	}
	if f := detectContainerDKMSFinding(); f != nil {
		t.Errorf("container without DKMS packages must produce no finding, got %+v", f)
	}
}

func TestDetectContainerDKMSFinding_ReportsStrayPackageWithHostCommands(t *testing.T) {
	orig := runCommand
	defer func() { runCommand = orig }()
	runCommand = func(name string, args ...string) (string, error) {
		switch name {
		case "systemd-detect-virt":
			return "lxc\n", nil
		case "dpkg-query":
			// Only amneziawg-dkms is installed here.
			for _, a := range args {
				if a == "amneziawg-dkms" {
					return "installed", nil
				}
			}
			return "not-installed", nil
		case "uname":
			return "7.0.14-5-pve\n", nil
		case "dpkg":
			return "amd64\n", nil
		}
		return "", nil
	}

	f := detectContainerDKMSFinding()
	if f == nil {
		t.Fatal("a container carrying amneziawg-dkms must produce a finding")
	}
	if !f.InContainer || f.ContainerType != "lxc" {
		t.Errorf("finding does not describe the container: %+v", f)
	}
	if len(f.StrayPackages) != 1 || f.StrayPackages[0] != "amneziawg-dkms" {
		t.Errorf("stray packages = %v, want only amneziawg-dkms", f.StrayPackages)
	}
	if len(f.HostCommands) == 0 {
		t.Error("a finding without host commands leaves the operator with nothing to do")
	}
	if f.Explanation == "" {
		t.Error("the finding must explain why the build cannot succeed here")
	}
}

// errDKMSPackageAbsent stands in for dpkg-query's non-zero exit on an unknown
// package, which is how absence is reported.
var errDKMSPackageAbsent = &dkmsQueryError{}

type dkmsQueryError struct{}

func (*dkmsQueryError) Error() string { return "no packages found matching" }
