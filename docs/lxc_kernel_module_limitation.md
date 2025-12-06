# PROXMOX LXC - KERNEL MODULE LIMITATION

## PROBLEM IDENTIFIZIERT

**Du bist in einem Proxmox LXC Container - KERNEL-MODULE KÖNNEN NICHT GELADEN WERDEN**

### AKTUELLER STATUS

```bash
Umgebung: Proxmox LXC Container
Kernel (running): 6.17.2-2-pve (Proxmox Host Kernel)
Module Directory: /lib/modules/ (Container hat eigene Module)
  - 6.1.0-38-rt-amd64
  - 6.1.0-40-rt-amd64
  - 6.12.48+deb13-rt-amd64
  - 6.12.57+deb13-rt-amd64
Missing: /lib/modules/6.17.2-2-pve (Host Kernel Modules)
```

**KERNPROBLEM:**
- LXC Container läuft auf **Host Kernel** (6.17.2-2-pve)
- Container hat **keine Kernel-Module** für Host Kernel
- Container **kann keine Kernel-Module laden** (shared kernel)

---

## LXC vs VM - FUNDAMENTAL UNTERSCHIED

### LXC CONTAINER (Deine Situation)
```
┌─────────────────────────────────────┐
│   Proxmox Host                      │
│   Kernel: 6.17.2-2-pve             │
│   ├── WireGuard Modul ✅           │
│   ├── ovpn Modul ❓                │
│   └── Alle Kernel-Module           │
│                                     │
│   ┌───────────────────────────┐    │
│   │ LXC Container (privycs)   │    │
│   │ Kernel: SHARED (6.17.2)  │    │
│   │ Module: KANN NICHT LADEN │    │
│   │ /lib/modules: Container   │    │
│   └───────────────────────────┘    │
└─────────────────────────────────────┘
```

**Limitation:**
- ❌ Container kann KEINE Kernel-Module laden
- ❌ modprobe funktioniert nicht (Module nicht für Host Kernel)
- ✅ Container nutzt Module die HOST bereits geladen hat

### KVM VM (Alternative)
```
┌─────────────────────────────────────┐
│   Proxmox Host                      │
│   Kernel: 6.17.2-2-pve             │
│                                     │
│   ┌───────────────────────────┐    │
│   │ KVM VM (privycs)          │    │
│   │ Kernel: EIGENER Kernel    │    │
│   │ Module: VOLLE KONTROLLE   │    │
│   │ modprobe: ✅ FUNKTIONIERT│    │
│   └───────────────────────────┘    │
└─────────────────────────────────────┘
```

**Vorteil:**
- ✅ VM hat eigenen Kernel
- ✅ Volle Kontrolle über Kernel-Module
- ✅ modprobe funktioniert
- ❌ Mehr Overhead (eigener Kernel)

---

## OPENVPN DCO IN LXC - WAS IST MÖGLICH?

### OPTION 1: HOST KERNEL MODUL (EMPFOHLEN)

**Wenn der Proxmox Host das `ovpn` Modul hat:**

**Schritt 1: Prüfe auf dem Proxmox Host**
```bash
# Auf Proxmox Host (NICHT im Container):
ssh root@proxmox-host

# Prüfe ob ovpn Modul verfügbar ist
modinfo ovpn

# Wenn verfügbar, lade es
modprobe ovpn

# Prüfe ob geladen
lsmod | grep ovpn
```

**Schritt 2: Container kann Modul dann nutzen**
```bash
# Im LXC Container:
# Modul wird vom Host geerbt - OpenVPN DCO sollte funktionieren
openvpn --version  # Sollte DCO Support zeigen
```

**Voraussetzung:**
- Proxmox Host muss Kernel 6.16+ haben ✅ (du hast 6.17.2)
- ovpn Modul muss im Host-Kernel kompiliert sein

### OPTION 2: PRIVILEGED CONTAINER + BIND MOUNT

**LXC Container als Privileged laufen lassen:**

**Schritt 1: Container Config auf Proxmox Host**
```bash
# Auf Proxmox Host:
nano /etc/pve/lxc/[CONTAINER_ID].conf

# Füge hinzu:
lxc.mount.entry: /lib/modules lib/modules none bind,ro 0 0
lxc.apparmor.profile: unconfined
lxc.cgroup.devices.allow: c 10:200 rwm  # TUN device (bereits vorhanden)
```

**Schritt 2: Container Neustart**
```bash
pct stop [CONTAINER_ID]
pct start [CONTAINER_ID]
```

**Schritt 3: Im Container prüfen**
```bash
ls -la /lib/modules/6.17.2-2-pve  # Sollte jetzt existieren
modprobe ovpn  # Sollte funktionieren
```

### OPTION 3: VM STATT LXC (PLAN B)

**Wenn LXC nicht funktioniert:**
- Privycs als KVM VM statt LXC deployen
- Volle Kernel-Kontrolle
- Alle Module können geladen werden
- Nachteil: Mehr Resource Overhead

---

## WIREGUARD FUNKTIONIERT BEREITS - WARUM?

**Warum funktioniert WireGuard in deinem LXC?**

```bash
# WireGuard Modul ist bereits auf Host geladen:
# Proxmox Host hat WireGuard Support built-in
# Container nutzt Host's WireGuard Kernel-Modul
# Keine modprobe im Container nötig
```

**Das gleiche könnte mit ovpn funktionieren:**
- Wenn Proxmox Host ovpn Modul hat
- Dann kann LXC Container es nutzen
- OHNE eigenes modprobe im Container

---

## NÄCHSTE SCHRITTE - PRIORISIERUNG

### SOFORT: PRÜFE PROXMOX HOST

**1. SSH zum Proxmox Host**
```bash
ssh root@[PROXMOX_HOST_IP]
```

**2. Prüfe Kernel Version**
```bash
uname -r
# Sollte 6.17.2-2-pve sein (gleich wie Container)
```

**3. Prüfe ob ovpn Modul vorhanden**
```bash
modinfo ovpn 2>&1 | head -20
```

**4. Wenn vorhanden, lade es**
```bash
modprobe ovpn
lsmod | grep ovpn
```

**5. Wenn geladen, teste im Container**
```bash
# Zurück im LXC Container:
# ovpn Modul sollte jetzt verfügbar sein
```

### FALLBACK: BLEIB BEI WIREGUARD

**Wenn ovpn Modul nicht verfügbar:**
- ✅ WireGuard funktioniert PERFEKT in LXC
- ✅ 62 Namespaces laufen stabil
- ✅ Niedrigster Resource-Verbrauch
- ⚠️ OpenVPN DCO benötigt Host-Support

**Für "Swiss Army Knife" Strategie:**
- WireGuard: Primary (✅ funktioniert)
- IPsec: Enterprise (✅ StrongSwan funktioniert)
- OpenVPN: Legacy Fallback mit userspace (⚠️ für 1-2 Tunnels OK)

---

## ZUSAMMENFASSUNG

**KERNAUSSAGE:**
In Proxmox LXC kannst du KEINE Kernel-Module installieren/laden.

**ABER:**
Du kannst Kernel-Module nutzen die der **Proxmox Host** bereits geladen hat.

**AKTION ERFORDERLICH:**
1. Prüfe auf Proxmox Host ob `ovpn` Modul verfügbar ist
2. Wenn ja: Lade es auf Host → Container kann es nutzen
3. Wenn nein: Bleib bei WireGuard (funktioniert perfekt)

**REALITÄT:**
LXC ist Container-Virtualisierung mit Shared Kernel.
Kernel-Module sind Host-Responsibility, nicht Container-Responsibility.

WireGuard funktioniert weil Proxmox Host es bereits hat.
OpenVPN DCO würde genauso funktionieren - wenn Host es hat.
