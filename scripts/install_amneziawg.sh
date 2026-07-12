#!/usr/bin/env bash
#
# install_amneziawg.sh
#
# Distro-aware AmneziaWG installer for Privycs.
#
# AWG is a WireGuard fork that adds DPI-bypass obfuscation while keeping
# the underlying crypto identical. The kernel module must be loaded on
# the host (LXC containers share the host kernel and cannot load modules
# themselves), the userspace tools (awg, awg-quick) can run anywhere.
#
# Modes (auto-detected):
#
#   host                — bare metal or VM. Installs amneziawg-dkms +
#                         amneziawg-tools, build deps, kernel headers.
#                         Verifies the module loads.
#
#   container           — LXC (or any environment that does not own its
#                         kernel). Installs only amneziawg-tools and
#                         verifies that the host kernel already has the
#                         amneziawg module loaded. If not, exits 3 and
#                         tells the operator to run this script on the
#                         host first.
#
# Supported distros: Ubuntu, Debian (incl. Proxmox VE), Fedora, RHEL,
# CentOS Stream, Rocky, AlmaLinux. The Amnezia upstream only publishes
# an Ubuntu PPA and a Fedora COPR; for Debian / Proxmox we point at the
# Ubuntu jammy PPA which is the most ABI-compatible target. The user-
# space build links libc only and runs across glibc versions forward.
#
# Idempotency: this script can be re-run on the same host without harm.
# All apt / dnf operations are conditional, the keyring is overwritten
# in-place, the source list is rewritten verbatim. Exit codes:
#
#   0   success — module loaded (host) or visible from container
#   1   missing prerequisite (no kernel headers, unsupported distro)
#   2   DKMS build failed — see /var/lib/dkms/amneziawg/*/build/make.log
#   3   container mode but host has no amneziawg module loaded
#   4   user is not root and sudo is not available

set -euo pipefail

readonly AMNEZIA_GPG_KEY_ID="57290828"
readonly AMNEZIA_GPG_KEYRING="/etc/apt/keyrings/amnezia.gpg"
readonly AMNEZIA_APT_LIST="/etc/apt/sources.list.d/amnezia.list"
readonly AMNEZIA_PPA_SUITE="jammy"
readonly AMNEZIA_PPA_URL="https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu"
readonly FEDORA_COPR="amneziavpn/amneziawg"
readonly MODULE_LOAD_FILE="/etc/modules-load.d/amneziawg.conf"

log()  { printf '[install_amneziawg] %s\n' "$*"; }
warn() { printf '[install_amneziawg] WARN: %s\n' "$*" >&2; }
die()  { printf '[install_amneziawg] ERROR: %s\n' "$*" >&2; exit "${2:-1}"; }

# ---------------------------------------------------------------------------
# Privilege handling — script needs root for apt/dnf, modprobe, file writes.
# Re-exec via sudo if available and we are not yet root.

require_root() {
    if [ "$(id -u)" -eq 0 ]; then
        return 0
    fi
    if command -v sudo >/dev/null 2>&1; then
        log "Re-executing under sudo..."
        exec sudo --preserve-env=PATH -- "$0" "$@"
    fi
    die "Must run as root or via sudo." 4
}

# ---------------------------------------------------------------------------
# Environment detection.

detect_runtime() {
    # Returns "container" if running inside an LXC / lxc / docker container
    # that does not own its kernel, "host" otherwise.
    local virt
    virt="$(systemd-detect-virt --container 2>/dev/null || echo none)"
    case "$virt" in
        none) echo "host" ;;
        *)    echo "container" ;;
    esac
}

detect_distro() {
    # Returns "ubuntu" | "debian" | "fedora" | "rhel" | "unsupported".
    if [ ! -r /etc/os-release ]; then
        echo "unsupported"
        return
    fi
    # shellcheck disable=SC1091
    . /etc/os-release
    case "${ID:-}" in
        ubuntu) echo "ubuntu" ;;
        debian) echo "debian" ;;
        fedora) echo "fedora" ;;
        rhel|centos|rocky|almalinux) echo "rhel" ;;
        *)
            # Proxmox VE reports ID=debian via /etc/os-release.
            # Treat any debian-derivative as debian.
            case "${ID_LIKE:-}" in
                *debian*) echo "debian" ;;
                *rhel*|*fedora*) echo "rhel" ;;
                *) echo "unsupported" ;;
            esac
            ;;
    esac
}

is_proxmox_kernel() {
    # Proxmox VE kernels are named <ver>-pve. Headers package is named
    # proxmox-headers-<ver>-pve, NOT linux-headers-*.
    [[ "$(uname -r)" == *-pve ]]
}

headers_pkg_for_kernel() {
    # Echoes the headers package name appropriate for the running kernel
    # on Debian/Ubuntu. Only meaningful when distro family is debian.
    if is_proxmox_kernel; then
        echo "proxmox-headers-$(uname -r)"
    else
        echo "linux-headers-$(uname -r)"
    fi
}

headers_meta_for_kernel() {
    # Echoes the headers METAPACKAGE that tracks the kernel series forward, so
    # a future kernel upgrade pulls matching headers and DKMS auto-rebuilds AWG
    # on the new kernel. Unlike headers_pkg_for_kernel (pinned to the running
    # kernel for the immediate build), this follows future kernels. Only
    # meaningful when distro family is debian.
    if is_proxmox_kernel; then
        echo "proxmox-default-headers"
        return
    fi
    local id=""
    if [ -r /etc/os-release ]; then
        # shellcheck disable=SC1091
        id="$(. /etc/os-release && echo "${ID:-}")"
    fi
    if [ "$id" = "ubuntu" ]; then
        echo "linux-headers-generic"
    else
        echo "linux-headers-$(dpkg --print-architecture)"
    fi
}

# ---------------------------------------------------------------------------
# Per-distro repo setup. These functions are idempotent.

setup_repo_debian() {
    # Modern keyring style — no apt-key, which Debian 12+ removed entirely.
    log "Setting up Amnezia apt repository (Ubuntu PPA, suite=$AMNEZIA_PPA_SUITE)..."
    install -d -m 0755 /etc/apt/keyrings

    apt-get update -qq || true
    apt-get install -y --no-install-recommends gnupg2 ca-certificates curl

    # Fetch the PPA signing key from keyserver.ubuntu.com and dearmor it.
    # The 0x prefix is required by the lookup endpoint.
    curl -fsSL \
        "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x${AMNEZIA_GPG_KEY_ID}" \
        | gpg --dearmor --yes -o "$AMNEZIA_GPG_KEYRING"
    chmod 0644 "$AMNEZIA_GPG_KEYRING"

    cat > "$AMNEZIA_APT_LIST" <<EOF
# AmneziaWG — managed by privycs/scripts/install_amneziawg.sh
# Pinned to suite=$AMNEZIA_PPA_SUITE for forward-compatibility on Debian
# Trixie / Proxmox 9. Do not hand-edit; re-run the installer to refresh.
deb [signed-by=$AMNEZIA_GPG_KEYRING] $AMNEZIA_PPA_URL $AMNEZIA_PPA_SUITE main
EOF

    apt-get update -qq
}

setup_repo_fedora() {
    log "Enabling Amnezia COPR ($FEDORA_COPR)..."
    if ! command -v dnf >/dev/null 2>&1; then
        die "dnf not found — required for Fedora/RHEL install path."
    fi
    if ! dnf -y install dnf-plugins-core >/dev/null 2>&1; then
        warn "dnf-plugins-core install failed; copr enable may also fail."
    fi
    # The COPR has no epel-10 / rhel-10 chroot; on EL10+ dnf auto-detects epel-10,
    # 'copr enable' errors ("repository epel-10-x86_64 does not exist") and writes
    # NO repo file. Enable the native CentOS Stream 10 chroot explicitly -- it is
    # binary-compatible with AlmaLinux/RHEL 10. EL8/9 auto-detect works as-is.
    local el_major
    el_major="$(rpm -E %rhel 2>/dev/null || echo 0)"
    if [ "$el_major" -ge 10 ] 2>/dev/null; then
        log "EL$el_major: enabling $FEDORA_COPR centos-stream-${el_major}-$(uname -m) chroot"
        dnf -y copr enable "$FEDORA_COPR" "centos-stream-${el_major}-$(uname -m)" \
            || dnf -y copr enable "$FEDORA_COPR"
    else
        dnf -y copr enable "$FEDORA_COPR"
    fi
}

# ---------------------------------------------------------------------------
# Install paths.

install_host_debian() {
    log "Installing build prerequisites (gcc, dkms, kernel headers)..."
    local headers_pkg headers_meta
    headers_pkg="$(headers_pkg_for_kernel)"
    headers_meta="$(headers_meta_for_kernel)"

    # build-essential pulls gcc + make + libc-dev. dwarves provides pahole
    # for BTF generation (silences a DKMS warning, otherwise harmless).
    apt-get install -y --no-install-recommends \
        build-essential dkms dwarves "$headers_pkg" \
        || die "Failed to install build prerequisites. Is $headers_pkg available for this kernel?" 1

    # Best-effort: also pull the headers METAPACKAGE so a future kernel upgrade
    # drags in matching headers and DKMS auto-rebuilds AWG on the new kernel.
    # Warn-only — minimal/offline mirrors may lack it, and the pinned install
    # above already covers the running kernel for the immediate build.
    apt-get install -y --no-install-recommends "$headers_meta" \
        || log "warn: headers metapackage $headers_meta unavailable — DKMS auto-rebuild on future kernels may lag"

    setup_repo_debian
    log "Installing amneziawg-dkms + amneziawg-tools..."
    if ! apt-get install -y --no-install-recommends amneziawg-dkms amneziawg-tools; then
        die "DKMS build failed. Inspect /var/lib/dkms/amneziawg/*/build/make.log" 2
    fi
}

install_host_fedora() {
    setup_repo_fedora
    log "Installing development tools, dkms, kernel-devel..."
    # dkms lives in EPEL -- enable it before pulling build deps, or the whole
    # AWG install aborts here ('dkms: command not found', no kernel module built).
    dnf -y install epel-release >/dev/null 2>&1 || true
    dnf -y install gcc make dkms \
        || die "Failed to install build prerequisites (gcc/make/dkms). Is EPEL reachable?" 1
    # DKMS needs kernel headers matching the RUNNING kernel. The exact-version
    # package is not always in the repos (kernel updated but not rebooted), so try
    # the exact match, then fall back to the generic kernel-devel.
    if ! dnf -y install "kernel-devel-$(uname -r)"; then
        warn "kernel-devel-$(uname -r) unavailable; installing generic kernel-devel (a reboot may be needed to match the running kernel)."
        dnf -y install kernel-devel || die "Failed to install kernel-devel." 1
    fi

    # The amneziawg-dkms pre_build downloads the kernel source via dnf, which may
    # need to import repo GPG keys -- an interactive 'Is this ok [y/N]' prompt in
    # the non-TTY DKMS build hangs forever (observed on EL10 with PGDG repos
    # enabled). Pre-import all known repo keys so the source download runs
    # unattended.
    rpm --import /etc/pki/rpm-gpg/* 2>/dev/null || true

    log "Installing amneziawg-dkms + amneziawg-tools..."
    if ! dnf -y install amneziawg-dkms amneziawg-tools; then
        die "DKMS build failed. Inspect /var/lib/dkms/amneziawg/*/build/make.log" 2
    fi
}

install_container_debian() {
    setup_repo_debian
    log "Installing amneziawg-tools (userspace only — no kernel module in container)..."
    apt-get install -y --no-install-recommends amneziawg-tools
}

install_container_fedora() {
    setup_repo_fedora
    log "Installing amneziawg-tools (userspace only)..."
    dnf -y install amneziawg-tools
}

# ---------------------------------------------------------------------------
# Verification.

verify_host() {
    log "Loading amneziawg kernel module..."
    if ! modprobe amneziawg; then
        die "modprobe amneziawg failed even though the package installed. Check 'dmesg | tail'." 2
    fi
    if ! lsmod | grep -q '^amneziawg '; then
        die "Module loaded but not visible in lsmod. Inconsistent kernel state." 2
    fi

    # Persist auto-load across reboots so the module is available before
    # the agent restarts an awg-quick@-unit.
    echo amneziawg > "$MODULE_LOAD_FILE"
    chmod 0644 "$MODULE_LOAD_FILE"

    log "Module loaded. Userspace binaries:"
    awg --version || true
    awg-quick --help 2>&1 | head -1 || true

    log "Done. Server-side ready for AmneziaWG interfaces."
}

verify_container() {
    if ! command -v awg >/dev/null 2>&1 || ! command -v awg-quick >/dev/null 2>&1; then
        die "amneziawg-tools install completed but awg/awg-quick are not on PATH." 1
    fi

    # The container shares the host kernel — so the kernel module must
    # already be loaded on the host. We cannot modprobe from inside an
    # unprivileged LXC. Best signal: try `awg show` and look at result.
    log "Userspace tools installed. Probing host kernel module..."
    if awg show >/dev/null 2>&1; then
        log "Done. Container can use AWG via host kernel module."
        return 0
    fi

    warn "Could not confirm host has amneziawg loaded."
    warn "Run this script ON THE HOST first, then re-run inside the container."
    exit 3
}

# ---------------------------------------------------------------------------
# Main.

main() {
    require_root "$@"

    local distro runtime
    distro="$(detect_distro)"
    runtime="$(detect_runtime)"

    log "Distro: $distro    Runtime: $runtime    Kernel: $(uname -r)"

    case "$distro" in
        unsupported)
            die "Unsupported distribution. AWG requires Ubuntu, Debian (incl. Proxmox), Fedora, or RHEL-family." 1
            ;;
    esac

    case "$runtime:$distro" in
        host:ubuntu|host:debian)      install_host_debian      ;;
        host:fedora|host:rhel)        install_host_fedora      ;;
        container:ubuntu|container:debian) install_container_debian ;;
        container:fedora|container:rhel)   install_container_fedora ;;
        *) die "Unhandled runtime/distro combination: $runtime:$distro" 1 ;;
    esac

    case "$runtime" in
        host)      verify_host      ;;
        container) verify_container ;;
    esac
}

main "$@"
