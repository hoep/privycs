package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Kernel-header handling shared by every path that can trigger a DKMS build.
//
// Three paths compile kernel modules on an agent: the AmneziaWG install, a
// system upgrade that carries a new kernel or a new amneziawg-dkms, and the
// post-reboot self-heal. Only the install path used to know how to obtain build
// input, which is why a kernel arriving through `apt-get dist-upgrade` left DKMS
// with nothing to build against and the module silently stayed unbuilt.
//
// Two packages matter and they are not interchangeable:
//
//   - the PINNED headers for the running kernel, which DKMS needs right now.
//     A metapackage must never be substituted for these: it tracks the newest
//     kernel, not the booted one, so it would only move the failure into the
//     module build.
//   - the headers METAPACKAGE, which drags matching headers in on FUTURE kernel
//     upgrades so DKMS rebuilds by itself. Missing this is what turns a single
//     forgotten install into a recurring failure after every kernel update.

// kernelHeadersPackage returns the headers package pinned to the running kernel.
// Proxmox ships its own kernel series and names the headers accordingly.
func kernelHeadersPackage(kernel string) string {
	if strings.HasSuffix(kernel, "-pve") {
		return "proxmox-headers-" + kernel
	}
	return "linux-headers-" + kernel
}

// kernelHeadersMetaPackage returns the metapackage that keeps headers arriving
// with future kernels. Proxmox uses proxmox-default-headers, Ubuntu ships
// linux-headers-generic, plain Debian uses the per-architecture metapackage.
func kernelHeadersMetaPackage(kernel, arch string) string {
	switch {
	case strings.HasSuffix(kernel, "-pve"):
		return "proxmox-default-headers"
	case osReleaseID() == "ubuntu":
		return "linux-headers-generic"
	default:
		if arch == "" {
			arch = "amd64"
		}
		return "linux-headers-" + arch
	}
}

// dpkgArchitecture reports the dpkg architecture, defaulting to amd64 when the
// query fails (the value is only used to name a metapackage).
func dpkgArchitecture() string {
	if out, err := runCommand("dpkg", "--print-architecture"); err == nil {
		if a := strings.TrimSpace(out); a != "" {
			return a
		}
	}
	return "amd64"
}

// ensureKernelHeaders installs the build prerequisites for DKMS: the pinned
// headers for the running kernel plus the metapackage for future ones.
//
// It is APT-only and host-only; callers must not invoke it inside a container,
// where the kernel belongs to the host and no build can succeed. Progress is
// appended to output when one is supplied.
//
// The returned error covers only the pinned headers, because that is what
// blocks the build at hand. A missing metapackage is reported through output
// and logged, never returned: minimal or offline mirrors legitimately lack it,
// and failing the caller over a future-proofing step would be worse than the
// lag it prevents.
func ensureKernelHeaders(output *strings.Builder) error {
	write := func(s string) {
		if output != nil {
			output.WriteString(s)
		}
	}

	kernel := strings.TrimSpace(runtimeUname())
	if kernel == "" {
		return fmt.Errorf("could not determine the running kernel")
	}
	headersPkg := kernelHeadersPackage(kernel)

	buildPkgs := []string{"build-essential", "dkms", "dwarves", headersPkg}
	out, err := runCommand("apt-get", append([]string{"install", "-y", "--no-install-recommends"}, buildPkgs...)...)
	write(out)
	if err != nil {
		// Headers for the RUNNING kernel can be absent from the configured repos
		// (common on cloud images whose booted kernel trails the mirror). Refresh
		// the index once and retry the EXACT package -- never a metapackage.
		_, _ = runCommand("apt-get", "update")
		out2, err2 := runCommand("apt-get", append([]string{"install", "-y", "--no-install-recommends"}, buildPkgs...)...)
		write(out2)
		if err2 != nil {
			return fmt.Errorf("%s", kernelHeadersErrorHint(kernel, headersPkg, err2))
		}
	}
	write("[ok] kernel headers present for " + kernel + " (" + headersPkg + ")\n")

	meta := kernelHeadersMetaPackage(kernel, dpkgArchitecture())
	if mout, merr := runCommand("apt-get", "install", "-y", "--no-install-recommends", meta); merr != nil {
		write("[warn] headers metapackage " + meta + " unavailable -- DKMS auto-rebuild on future kernels may lag: " + merr.Error() + "\n")
		logger.Warning("kernel headers: metapackage %s unavailable: %v", meta, merr)
	} else {
		write(mout)
		write("[ok] headers metapackage " + meta + " installed (future kernels rebuild DKMS automatically)\n")
	}
	return nil
}

// ---------------------------------------------------------------------------
// Container case
// ---------------------------------------------------------------------------

// ContainerDKMSFinding describes a DKMS package sitting inside a container,
// where it can never build: the container has no kernel headers and may not
// load modules, because the kernel belongs to the host.
//
// The agent cannot fix this from inside, so the finding carries the commands an
// operator has to run ON THE HOST. It is surfaced to the UI rather than acted
// upon, since removing packages or touching the host is the operator's call.
type ContainerDKMSFinding struct {
	InContainer   bool     `json:"in_container"`
	ContainerType string   `json:"container_type,omitempty"`
	Kernel        string   `json:"kernel"`
	StrayPackages []string `json:"stray_packages,omitempty"`
	HostCommands  []string `json:"host_commands,omitempty"`
	Explanation   string   `json:"explanation,omitempty"`
}

// containerDKMSPackages lists the DKMS packages we know about that are
// installed but cannot build here.
var containerDKMSPackages = []string{"amneziawg-dkms", "wireguard-dkms"}

// detectContainerDKMSFinding reports stray DKMS packages inside a container and
// the host-side commands that actually resolve them. Returns nil on a host, or
// when the container carries no such package.
func detectContainerDKMSFinding() *ContainerDKMSFinding {
	if !detectIsContainer() {
		return nil
	}

	var stray []string
	for _, pkg := range containerDKMSPackages {
		if out, err := runCommand("dpkg-query", "-W", "-f=${db:Status-Status}", pkg); err == nil {
			if strings.TrimSpace(out) == "installed" {
				stray = append(stray, pkg)
			}
		}
	}
	if len(stray) == 0 {
		return nil
	}

	kernel := strings.TrimSpace(runtimeUname())
	ctype := ""
	if out, err := runCommand("systemd-detect-virt", "--container"); err == nil {
		ctype = strings.TrimSpace(out)
	}

	return &ContainerDKMSFinding{
		InContainer:   true,
		ContainerType: ctype,
		Kernel:        kernel,
		StrayPackages: stray,
		HostCommands:  containerDKMSHostCommands(kernel, stray),
		Explanation: "This agent runs inside a container and shares the host kernel, so a DKMS module can neither " +
			"build nor load here -- the \"no kernel headers found\" error on every upgrade comes from these packages. " +
			"The module itself belongs to the host. Run the commands below ON THE HOST, then remove the stray " +
			"packages in this container.",
	}
}

// prepareDKMSBuildInput runs before a system upgrade so a kernel or DKMS package
// arriving with it has something to build against.
//
// On a host it installs the pinned headers plus the metapackage. A failure is
// reported but never aborts the upgrade: the rest of the packages are unrelated
// to DKMS, and blocking security updates because a module cannot build would
// trade a small problem for a larger one. The warning is what tells the operator
// that a module may need attention afterwards.
//
// Inside a container it installs nothing -- there is no kernel to build for --
// and instead reports the stray DKMS packages together with the host-side
// commands that resolve them, which the UI surfaces as a dialog.
func (w *WebSocketAgent) prepareDKMSBuildInput(pm PackageManager) {
	if finding := detectContainerDKMSFinding(); finding != nil {
		w.sendUpgradeOutput("warning", fmt.Sprintf(
			"Container detected (%s): %s cannot build here and will report \"no kernel headers found\". This is a host-side task.",
			finding.ContainerType, strings.Join(finding.StrayPackages, ", ")))
		w.sendUpdateResult("dkms_host_action_required", map[string]interface{}{
			"in_container":   finding.InContainer,
			"container_type": finding.ContainerType,
			"kernel":         finding.Kernel,
			"stray_packages": finding.StrayPackages,
			"host_commands":  finding.HostCommands,
			"explanation":    finding.Explanation,
		})
		logger.Info("System upgrade: container with stray DKMS packages %v -- reported host action to the gateway",
			finding.StrayPackages)
		return
	}

	// Containers aside, only APT is wired for header handling. Other package
	// managers install kernel-devel through their own dependency chains.
	if pm != PackageManagerAPT || detectIsContainer() {
		return
	}

	var out strings.Builder
	if err := ensureKernelHeaders(&out); err != nil {
		w.sendUpgradeOutput("warning", "Kernel headers could not be prepared -- DKMS modules may fail to build: "+err.Error())
		logger.Warning("System upgrade: ensureKernelHeaders failed: %v", err)
		return
	}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "[ok]") || strings.HasPrefix(s, "[warn]") {
			w.sendUpgradeOutput("info", s)
		}
	}
	logger.Info("System upgrade: kernel headers prepared for DKMS")
}

// containerDKMSHostCommands renders the operator instructions: build the module
// on the host, keep future kernels covered, then drop the packages that cannot
// do anything inside the container.
func containerDKMSHostCommands(kernel string, stray []string) []string {
	cmds := []string{
		"# --- on the Proxmox/VM HOST ---",
		"apt-get install -y " + kernelHeadersPackage(kernel),
		"apt-get install -y " + kernelHeadersMetaPackage(kernel, dpkgArchitecture()) + "   # future kernels rebuild DKMS automatically",
		"dkms autoinstall -k " + kernel,
		"modprobe amneziawg && echo amneziawg > /etc/modules-load.d/amneziawg.conf",
	}
	if len(stray) > 0 {
		cmds = append(cmds,
			"# --- in THIS container (the userspace tools stay) ---",
			"apt-get remove -y "+strings.Join(stray, " "),
		)
	}
	return cmds
}
