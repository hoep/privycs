# Solving iOS DNS Leaks: Why Your iPhone Ignores VPN DNS and How to Fix It

You set up a VPN. You configure DNS to point to your own server. You verify it works on macOS, Windows, Linux, Android. Then you test on an iPhone, and internal domains return NXDOMAIN. External DNS queries bypass the VPN entirely. FaceTime breaks. iMessage stops delivering.

Welcome to the most frustrating DNS behavior on any platform. iOS does not simply "use the DNS server you configure." It has multiple independent DNS resolution paths, automatic encrypted DNS upgrades, and a privacy relay system that each override your VPN DNS in different ways. Understanding and defeating each one is the only path to reliable DNS on iOS VPN connections.

---

## The Three DNS Bypass Mechanisms

iOS has three distinct mechanisms that can cause DNS to bypass your VPN. Each requires a different fix.

### 1. Encrypted DNS Auto-Upgrade (SVCB Discovery)

This is the most insidious bypass because it is invisible and automatic.

When iOS connects to a DNS server, it queries `_dns.resolver.arpa` for SVCB records (RFC 9462). This is a service discovery mechanism that asks: "Does this DNS server support encrypted DNS (DoH or DoQ)?"

If your upstream DNS server (say, AdGuard) responds with its encrypted DNS endpoint, iOS silently upgrades ALL DNS resolution to that endpoint -- bypassing your VPN DNS entirely. Your VPN tunnel carries zero DNS traffic. Internal domains get NXDOMAIN because the upstream encrypted DNS server knows nothing about `office.privycs.vpn`.

**The fix:** Block `_dns.resolver.arpa` at the DNS server level. In dnsmasq, a single line handles it:

```
local=/_dns.resolver.arpa/
```

This returns NXDOMAIN for the discovery query, preventing iOS from learning about encrypted DNS alternatives. iOS falls back to standard DNS resolution through the VPN tunnel.

### 2. iCloud Private Relay

Safari on iOS routes HTTP requests through Apple's Private Relay system (powered by Cloudflare). Private Relay does its own DNS resolution on the egress relay -- completely independent of your VPN DNS.

The result: you browse to `intranet.company.vpn` in Safari, and Cloudflare's DNS returns NXDOMAIN because it has never heard of your internal domain. Meanwhile, every other app works fine because they use the VPN's DNS.

**The fix:** The iOS mobileconfig profile includes a restrictions payload that disables Private Relay:

```xml
<key>PayloadType</key>
<string>com.apple.applicationaccess</string>
<key>allowCloudPrivateRelay</key>
<false/>
```

This forces Safari to use direct connections with VPN DNS resolution.

### 3. DNS-over-HTTPS/QUIC via ODoH

Even without `_dns.resolver.arpa` discovery, iOS may still use Apple's Oblivious DNS-over-HTTPS (ODoH) for certain system services. This is a privacy feature that routes DNS through Apple's relay network to Cloudflare's resolvers, and it operates independently of VPN DNS settings.

**The fix:** The VPN payload's `SupplementalMatchDomains` with an empty string catch-all forces iOS to route all DNS through the VPN tunnel. This overrides ODoH for all domains while the VPN is connected:

```xml
<key>SupplementalMatchDomains</key>
<array>
    <string></string>
</array>
```

---

## The DoT Payload Trap

If you read Apple's documentation, the obvious solution seems to be a `com.apple.dnsSettings.managed` payload with DNS-over-TLS (DoT) and a catch-all. Configure DoT to your VPN server, set `SupplementalMatchDomains` to catch-all, and iOS will send all DNS through encrypted DoT to your server.

This works -- but it breaks Apple services.

The `dnsSettings.managed` payload is an MDM-level system override. It applies to all apps, all network interfaces, and -- critically -- it applies even when the VPN tunnel is disconnected. During a network transition (WiFi to cellular, or a momentary VPN reconnection), the DoT server becomes unreachable but iOS still tries to route all DNS through it.

FaceTime uses SRV record lookups that time out. iMessage delivery stalls because APNs cannot resolve push endpoints. Apple's service discovery DNS (HTTPS/SVCB records for ECH) fails silently.

**The solution:** Scope the DoT payload to internal domains only. Instead of a catch-all, list your actual VPN domain suffixes:

```xml
<key>SupplementalMatchDomains</key>
<array>
    <string>privycs.vpn</string>
    <string>office.vpn</string>
</array>
```

Internal domains resolve via DoT through your VPN DNS. Apple services resolve normally. The VPN tunnel's own DNS catch-all (in the IKEv2 payload) handles everything else while the tunnel is active.

---

## The Complete iOS DNS Stack

Here is the full picture of how DNS resolution works on iOS with a properly configured Privycs VPN profile:

**VPN connected:**
1. iOS checks `SupplementalMatchDomains` in the IKEv2 VPN payload (catch-all)
2. All DNS queries go through the VPN tunnel to the agent's DNS server
3. dnsmasq on the agent resolves queries, forwarding to upstream for external domains
4. `_dns.resolver.arpa` blocked -- no encrypted DNS auto-upgrade
5. Private Relay disabled -- Safari uses direct connections
6. Internal VPN domains additionally protected by DoT for encrypted resolution

**VPN disconnected / reconnecting:**
1. The VPN DNS catch-all is inactive (tunnel down)
2. DoT payload only covers internal VPN domains -- Apple services use normal DNS
3. No DNS blackhole -- external resolution works immediately
4. Internal domains will fail (expected -- VPN is down)

This layered approach gives you reliable VPN DNS when connected and graceful degradation when disconnected.

---

## Debugging iOS DNS

When DNS is not working as expected on iOS, these diagnostic steps help isolate the layer:

**Check if the VPN tunnel is carrying DNS:** On the agent server, watch dnsmasq logs. If you see queries arriving, the tunnel DNS is working. If not, iOS is bypassing it.

**Check for encrypted DNS upgrade:** Query `_dns.resolver.arpa` from the agent's DNS server. If it returns SVCB records, the blocking is not in place.

**Check Private Relay status:** On the iPhone, go to Settings, iCloud, Private Relay. If it shows "Active" while VPN is connected, the restrictions payload is not installed correctly.

**Check DoT connectivity:** From a machine that can reach the agent, test DoT: `kdig @agent-ip +tls example.com`. If CoreDNS responds on port 853, DoT is working.

The difference between a working iOS VPN DNS setup and a broken one is often a single missing configuration line. But finding which line requires understanding all four bypass mechanisms and testing each one independently.
