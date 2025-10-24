# Troubleshooting

## Common Problems and Solutions

---

## Problem: Server Not Connecting

### Symptom
Server shows "Offline" in dashboard

### Diagnosis

**1. Is server reachable?**
```bash
ping SERVER_IP
```

**2. Is Privycs Agent installed?**
```bash
ssh root@server
systemctl status privycs-agent
```

**3. Are firewall ports open?**
```bash
# Port 443 TCP must be open
nc -zv gateway.example.com 443
```

### Solutions

**Restart agent:**
```bash
sudo systemctl restart privycs-agent
sudo systemctl status privycs-agent
```

**Check logs:**
```bash
sudo journalctl -u privycs-agent -n 100 --no-pager
```

**Token expired?**
Generate new token:
1. Privycs → Servers → [Server] → "Regenerate Token"
2. On server: `sudo /opt/privycs/agent reconnect --token NEW_TOKEN`

---

## Problem: VPN Connection Not Working

### Symptom
Peer cannot connect to VPN

### Diagnostic Steps

**1. Is interface running?**
- Interfaces → [Check interface] → Status must be "● Up"

**2. Correct endpoint address?**
```
In peer config should be:
Endpoint = vpn.example.com:51820

NOT:
Endpoint = 192.168.1.1:51820 (private IP)
```

**3. Firewall blocking?**
```bash
# On server
sudo iptables -L INPUT -v -n | grep 51820

# Should have ACCEPT for port 51820 UDP
```

**4. Peer added?**
- Peers → Check list → Peer must exist

### Solutions

**Restart interface:**
1. Interfaces → [Interface] → "Stop"
2. Wait 5 seconds
3. "Start"

**Add firewall rule:**
```bash
sudo ufw allow 51820/udp
# or
sudo iptables -A INPUT -p udp --dport 51820 -j ACCEPT
```

**Regenerate peer config:**
1. Peers → [Peer] → "Delete"
2. Create new with same name
3. Download config again

---

## Problem: VPN Connects but No Internet

### Symptom
VPN is connected, but websites do not load

### Diagnosis

**1. DNS working?**
```bash
# On client with active VPN
nslookup google.com

# Should return response
```

**2. NAT enabled?**
```bash
# On server
sudo iptables -t nat -L POSTROUTING -v -n

# Should have MASQUERADE for VPN network
```

**3. IP forwarding active?**
```bash
# On server
cat /proc/sys/net/ipv4/ip_forward

# Must be "1"
```

### Solutions

**DNS in peer config:**
```
[Interface]
DNS = 1.1.1.1, 1.0.0.1
```

**Enable NAT:**
```bash
sudo iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
```

**Enable IP forwarding:**
```bash
echo "net.ipv4.ip_forward=1" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

---

## Problem: Very Slow VPN Connection

### Symptom
VPN connects, but very slow (< 10 Mbps)

### Possible Causes

**1. Server overloaded**
- Dashboard → System Health → CPU > 80%?
- Solution: More powerful server or load balancing

**2. MTU problem**
```
Solution:
Interface → Edit → Set MTU to 1280
Reconnect client
```

**3. Server internet slow**
```bash
# Speedtest on server
curl -s https://raw.githubusercontent.com/sivel/speedtest-cli/master/speedtest.py | python3 -
```

**4. Too many clients**
- Count peers: Interfaces → [Interface] → Peers
- > 100 peers per server: Second interface on another server

---

## Problem: Dashboard Shows No Data

### Symptom
Dashboard is empty, no statistics

### Solutions

**1. Reload page**
```
Press F5 or Ctrl+R
```

**2. Check WebSocket connection**
- Is live indicator green in top right?
- If red: Open browser console (F12) → Look for errors

**3. Clear browser cache**
```
Ctrl+Shift+Del
→ Clear cache
→ Keep cookies
```

**4. Test another browser**
```
Does it work in Chrome/Firefox/Safari?
If yes: Browser problem
If no: Server problem
```

---

## Problem: Peer Connected but Cannot Ping Server

### Symptom
```bash
ping 10.8.0.1  # Server VPN IP
→ Request timeout
```

### Diagnosis

**1. Is interface really up?**
```bash
# On server
sudo wg show wg0
# Should show interface with peers
```

**2. Firewall blocking ICMP?**
```bash
# On server
sudo iptables -L INPUT -v -n | grep icmp
```

### Solutions

**Allow ICMP:**
```bash
sudo iptables -A INPUT -p icmp -j ACCEPT
```

**Restart interface:**
```bash
sudo wg-quick down wg0
sudo wg-quick up wg0
```

---

## Problem: Alerts Not Displayed

### Symptom
No alerts in Alert Center, even though attacks are happening

### Diagnosis

**1. CrowdSec running?**
```bash
sudo systemctl status crowdsec
```

**2. Suricata running?**
```bash
sudo systemctl status suricata
```

### Solutions

**Start services:**
```bash
sudo systemctl start crowdsec
sudo systemctl start suricata
sudo systemctl enable crowdsec
sudo systemctl enable suricata
```

**Check logs:**
```bash
sudo tail -f /var/log/crowdsec/crowdsec.log
sudo tail -f /var/log/suricata/fast.log
```

---

## Problem: "Out of Memory" Error

### Symptom
Server crashed, logs show "OOM" (Out of Memory)

### Short-term Solution

**Restart server:**
```bash
sudo reboot
```

### Long-term Solutions

**1. Install more RAM**
- Current: Check with `free -h`
- Required: Minimum 4GB for 100+ peers

**2. Enable swap**
```bash
sudo fallocate -l 2G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
```

**3. Check for memory leaks**
```bash
# Top processes sorted by RAM
ps aux --sort=-%mem | head -n 10
```

---

## Problem: Certificate Expired

### Symptom
Browser shows "Your connection is not private" or "Certificate expired"

### Solution

**Renew Let's Encrypt:**
```bash
sudo certbot renew
sudo systemctl reload nginx
```

**Or in Privycs:**
1. Settings → SSL Configuration
2. "Request Certificate" (Let's Encrypt)
3. Or: Upload new certificate

---

## Debug Tools

### WireGuard Status

```bash
sudo wg show all
```

**Interpret output:**
```
interface: wg0
  public key: abc123...
  private key: (hidden)
  listening port: 51820

peer: xyz789...
  endpoint: 78.54.123.45:43210
  allowed ips: 10.8.0.2/32
  latest handshake: 45 seconds ago  # ← IMPORTANT
  transfer: 1.2 GiB received, 890 MiB sent
```

**Latest handshake:**
- < 3 min: Peer is online
- > 3 min: Peer offline or issues

### Interface Status

```bash
sudo ip link show wg0
# Should show: state UP
```

### Routing Table

```bash
ip route show
```

**Should show:**
```
10.8.0.0/24 dev wg0 proto kernel scope link src 10.8.0.1
192.168.2.0/24 via 10.100.0.2 dev wg1
```

### Collect Logs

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

## Emergency Contacts

**If nothing works:**

1. **Support Ticket:**
   - Email: support@privycs.com
   - Attach logs (see above)
   - Problem description

2. **Community Forum:**
   - https://community.privycs.com
   - Many problems have been solved

3. **GitHub Issues:**
   - https://github.com/privycs/privycs/issues
   - For bug reports

---

**Next step:** 11_BEST_PRACTICES.md for recommendations

**Version:** 1.0
**Date:** October 2025
