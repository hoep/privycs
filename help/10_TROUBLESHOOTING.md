# Problemlösung (Troubleshooting)

## Häufige Probleme und Lösungen

---

## Problem: Server verbindet nicht

### Symptom
Server zeigt "Offline" im Dashboard

### Diagnose

**1. Ist Server erreichbar?**
```bash
ping SERVER_IP
```

**2. Ist Privycs Agent installiert?**
```bash
ssh root@server
systemctl status privycs-agent
```

**3. Sind Firewall-Ports offen?**
```bash
# Port 443 TCP muss offen sein
nc -zv gateway.example.com 443
```

### Lösungen

**Agent neu starten:**
```bash
sudo systemctl restart privycs-agent
sudo systemctl status privycs-agent
```

**Logs prüfen:**
```bash
sudo journalctl -u privycs-agent -n 100 --no-pager
```

**Token abgelaufen?**
Neuen Token generieren:
1. Privycs → Servers → [Server] → "Regenerate Token"
2. Auf Server: `sudo /opt/privycs/agent reconnect --token NEW_TOKEN`

---

## Problem: VPN-Verbindung funktioniert nicht

### Symptom
Peer kann sich nicht mit VPN verbinden

### Diagnose-Schritte

**1. Interface läuft?**
- Interfaces → [Interface prüfen] → Status muss "● Up"

**2. Richtige Endpoint-Adresse?**
```
In Peer-Config muss stehen:
Endpoint = vpn.example.com:51820

NICHT:
Endpoint = 192.168.1.1:51820 (private IP)
```

**3. Firewall blockiert?**
```bash
# Auf Server
sudo iptables -L INPUT -v -n | grep 51820

# Sollte ACCEPT haben für Port 51820 UDP
```

**4. Peer hinzugefügt?**
- Peers → Liste prüfen → Peer muss existieren

### Lösungen

**Interface neu starten:**
1. Interfaces → [Interface] → "Stop"
2. Warten 5 Sekunden
3. "Start"

**Firewall-Regel hinzufügen:**
```bash
sudo ufw allow 51820/udp
# oder
sudo iptables -A INPUT -p udp --dport 51820 -j ACCEPT
```

**Peer-Config neu generieren:**
1. Peers → [Peer] → "Delete"
2. Neu erstellen mit gleichem Namen
3. Config neu herunterladen

---

## Problem: VPN verbindet, aber kein Internet

### Symptom
VPN ist connected, aber Websites laden nicht

### Diagnose

**1. DNS funktioniert?**
```bash
# Auf Client mit aktivem VPN
nslookup google.com

# Sollte Antwort geben
```

**2. NAT aktiviert?**
```bash
# Auf Server
sudo iptables -t nat -L POSTROUTING -v -n

# Sollte MASQUERADE für VPN-Netz haben
```

**3. IP Forwarding aktiv?**
```bash
# Auf Server
cat /proc/sys/net/ipv4/ip_forward

# Muss "1" sein
```

### Lösungen

**DNS in Peer-Config:**
```
[Interface]
DNS = 1.1.1.1, 1.0.0.1
```

**NAT aktivieren:**
```bash
sudo iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
```

**IP Forwarding aktivieren:**
```bash
echo "net.ipv4.ip_forward=1" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

---

## Problem: Sehr langsame VPN-Verbindung

### Symptom
VPN verbindet, aber sehr langsam (< 10 Mbps)

### Mögliche Ursachen

**1. Server überlastet**
- Dashboard → System Health → CPU > 80%?
- Lösung: Stärkerer Server oder Load-Balancing

**2. MTU-Problem**
```
Lösung:
Interface → Edit → MTU auf 1280 setzen
Client neu verbinden
```

**3. Server-Internet langsam**
```bash
# Speedtest auf Server
curl -s https://raw.githubusercontent.com/sivel/speedtest-cli/master/speedtest.py | python3 -
```

**4. Zu viele Clients**
- Peers zählen: Interfaces → [Interface] → Peers
- > 100 Peers pro Server: Zweites Interface auf anderem Server

---

## Problem: Dashboard zeigt keine Daten

### Symptom
Dashboard ist leer, keine Statistiken

### Lösungen

**1. Seite neu laden**
```
F5 drücken oder Strg+R
```

**2. WebSocket-Verbindung prüfen**
- Live-Indikator oben rechts grün?
- Wenn rot: Browser-Console öffnen (F12) → Fehler suchen

**3. Browser-Cache leeren**
```
Strg+Shift+Del
→ Cache leeren
→ Cookies behalten
```

**4. Anderen Browser testen**
```
Funktioniert es in Chrome/Firefox/Safari?
Wenn ja: Browser-Problem
Wenn nein: Server-Problem
```

---

## Problem: Peer connected, aber kann Server nicht pingen

### Symptom
```bash
ping 10.8.0.1  # Server VPN-IP
→ Request timeout
```

### Diagnose

**1. Ist Interface wirklich up?**
```bash
# Auf Server
sudo wg show wg0
# Sollte Interface zeigen mit Peers
```

**2. Firewall blockiert ICMP?**
```bash
# Auf Server
sudo iptables -L INPUT -v -n | grep icmp
```

### Lösungen

**ICMP erlauben:**
```bash
sudo iptables -A INPUT -p icmp -j ACCEPT
```

**Interface neu starten:**
```bash
sudo wg-quick down wg0
sudo wg-quick up wg0
```

---

## Problem: Alerts werden nicht angezeigt

### Symptom
Keine Alerts im Alert-Center, obwohl Angriffe passieren

### Diagnose

**1. CrowdSec läuft?**
```bash
sudo systemctl status crowdsec
```

**2. Suricata läuft?**
```bash
sudo systemctl status suricata
```

### Lösungen

**Dienste starten:**
```bash
sudo systemctl start crowdsec
sudo systemctl start suricata
sudo systemctl enable crowdsec
sudo systemctl enable suricata
```

**Logs prüfen:**
```bash
sudo tail -f /var/log/crowdsec/crowdsec.log
sudo tail -f /var/log/suricata/fast.log
```

---

## Problem: "Out of Memory" Fehler

### Symptom
Server crashed, Logs zeigen "OOM" (Out of Memory)

### Kurzfristige Lösung

**Server neu starten:**
```bash
sudo reboot
```

### Langfristige Lösungen

**1. Mehr RAM installieren**
- Aktuell: `free -h` prüfen
- Benötigt: Mindestens 4GB für 100+ Peers

**2. Swap aktivieren**
```bash
sudo fallocate -l 2G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
```

**3. Memory Leaks prüfen**
```bash
# Top-Prozesse nach RAM sortiert
ps aux --sort=-%mem | head -n 10
```

---

## Problem: Zertifikat abgelaufen

### Symptom
Browser zeigt "Your connection is not private" oder "Certificate expired"

### Lösung

**Let's Encrypt erneuern:**
```bash
sudo certbot renew
sudo systemctl reload nginx
```

**Oder in Privycs:**
1. Settings → SSL Configuration
2. "Request Certificate" (Let's Encrypt)
3. Oder: Neues Zertifikat hochladen

---

## Debug-Tools

### WireGuard Status

```bash
sudo wg show all
```

**Ausgabe interpretieren:**
```
interface: wg0
  public key: abc123...
  private key: (hidden)
  listening port: 51820

peer: xyz789...
  endpoint: 78.54.123.45:43210
  allowed ips: 10.8.0.2/32
  latest handshake: 45 seconds ago  # ← WICHTIG
  transfer: 1.2 GiB received, 890 MiB sent
```

**Latest handshake:**
- < 3 Min: Peer ist online
- > 3 Min: Peer offline oder Probleme

### Interface-Status

```bash
sudo ip link show wg0
# Sollte zeigen: state UP
```

### Routing-Table

```bash
ip route show
```

**Sollte zeigen:**
```
10.8.0.0/24 dev wg0 proto kernel scope link src 10.8.0.1
192.168.2.0/24 via 10.100.0.2 dev wg1
```

### Logs sammeln

**Privycs Agent:**
```bash
sudo journalctl -u privycs-agent -n 100 --no-pager > privycs.log
```

**WireGuard:**
```bash
sudo journalctl -u wg-quick@wg0 -n 100 --no-pager > wg.log
```

**CrowdSec:**
```bash
sudo tail -n 100 /var/log/crowdsec/crowdsec.log > crowdsec.log
```

**System:**
```bash
dmesg | tail -n 100 > system.log
```

---

## Notfall-Kontakte

**Wenn nichts funktioniert:**

1. **Support-Ticket:**
   - E-Mail: support@privycs.com
   - Logs anhängen (siehe oben)
   - Problem-Beschreibung

2. **Community Forum:**
   - https://community.privycs.com
   - Viele Probleme wurden schon gelöst

3. **GitHub Issues:**
   - https://github.com/privycs/privycs/issues
   - Für Bug-Reports

---

**Nächster Schritt:** 11_BEST_PRACTICES.md für Empfehlungen

**Version:** 1.0
**Stand:** Oktober 2025
