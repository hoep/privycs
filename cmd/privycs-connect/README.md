# privycs-connect

NAT Traversal proxy for WireGuard VPN connections managed by Privycs.

privycs-connect is a lightweight userspace UDP proxy that sits between your local
WireGuard client and the remote VPN server. It provides a multi-method fallback
chain to establish connectivity even behind restrictive NATs and firewalls.

## How it works

```
WireGuard Client                privycs-connect               VPN Server
  (wg0 interface)                 (UDP proxy)               (WireGuard)
       |                              |                          |
       |--- UDP to 127.0.0.1:51821 ->|                          |
       |                              |--- 1. Direct UDP ------->|
       |                              |--- 2. STUN hole-punch -->|
       |                              |--- 3. TURN relay ------->|
       |                              |--- 4. TCP tunnel ------->|
       |                              |                          |
       |<-- UDP from 127.0.0.1:51821--|<-- response ------------|
```

The proxy tries each connection method in order and uses the first one that works:

1. **Direct UDP** - Standard WireGuard connection (works when UDP is not blocked)
2. **STUN** - NAT hole-punching via STUN binding discovery (works with most NAT types)
3. **TURN Relay** - Traffic relayed through the Privycs gateway (works with symmetric NAT)
4. **TCP Tunnel** - UDP-over-TCP with length-prefixed framing (works when all UDP is blocked)

## Installation

Download the binary for your platform from the
[latest release](https://github.com/hoep/privycs/releases/latest):

| Platform       | File                                          |
|--------------- |-----------------------------------------------|
| Linux x86_64   | `privycs-connect_*_linux_amd64.tar.gz`        |
| Linux ARM64    | `privycs-connect_*_linux_arm64.tar.gz`        |
| macOS x86_64   | `privycs-connect_*_darwin_amd64.tar.gz`       |
| macOS ARM64    | `privycs-connect_*_darwin_arm64.tar.gz`       |
| Windows x86_64 | `privycs-connect_*_windows_amd64.zip`         |
| Windows ARM64  | `privycs-connect_*_windows_arm64.zip`         |

Extract and place the binary in your PATH:

```bash
# Linux / macOS
tar xzf privycs-connect_*_linux_amd64.tar.gz
sudo mv privycs-connect /usr/local/bin/
```

```powershell
# Windows (PowerShell)
Expand-Archive privycs-connect_*_windows_amd64.zip -DestinationPath .
Move-Item privycs-connect.exe C:\Windows\System32\
```

No root or administrator privileges are required to run privycs-connect.

## Usage

There are three ways to provide connection configuration:

### Mode 1: Gateway API (recommended)

Fetch the peer configuration and NAT traversal endpoints directly from the
Privycs gateway. The gateway provides the server endpoint, STUN/TURN credentials,
and TCP tunnel information automatically.

```bash
privycs-connect \
  -gateway https://vpn.example.com \
  -token eyJhbGci... \
  -peer 3930
```

### Mode 2: Config file

Use a WireGuard .conf file. The proxy extracts the `Endpoint` from the [Peer]
section and connects directly (without STUN/TURN/TCP fallback unless combined
with Mode 3).

```bash
privycs-connect -config /path/to/peer.conf
```

### Mode 3: Hybrid (config file + API)

Load the base WireGuard config from a file, and supplement it with NAT traversal
information from the gateway API. This gives you the full fallback chain with a
locally stored config.

```bash
privycs-connect \
  -config /path/to/peer.conf \
  -gateway https://vpn.example.com \
  -token eyJhbGci... \
  -peer 3930
```

## WireGuard Client Configuration

After starting privycs-connect, configure your WireGuard client to use the local
proxy as its endpoint:

```ini
[Peer]
PublicKey = <server-public-key>
Endpoint = 127.0.0.1:51821
AllowedIPs = 0.0.0.0/0
PersistentKeepalive = 25
```

The key change is `Endpoint = 127.0.0.1:51821` -- WireGuard sends its UDP
packets to the local proxy, which handles the actual transport to the server.

## Command-Line Flags

```
-config string    WireGuard .conf file path
-gateway string   Gateway API URL (e.g. https://vpn.example.com)
-token string     API Bearer token for authentication
-peer string      WireGuard peer ID (fetches config from API)
-port int         Local UDP proxy port (default 51821)
-timeout int      Connection attempt timeout in seconds (default 5)
-verbose          Enable verbose logging
-version          Show version and exit
```

## Obtaining an API Token

Log in to the Privycs web interface and retrieve the token from the browser:

1. Open the Privycs dashboard in your browser
2. Open Developer Tools (F12) -> Console
3. Run: `localStorage.getItem('auth-token')`
4. Copy the returned token string

Or use the Privycs login API:

```bash
TOKEN=$(curl -s -X POST https://vpn.example.com/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"..."}' | jq -r '.token')
```

## Troubleshooting

**"all connection methods failed"**
- Verify the server endpoint is correct
- Check that at least one WireGuard interface is running on the server
- Ensure the gateway API is reachable (for STUN/TURN/TCP fallback)
- Use `-verbose` for detailed connection attempt logs

**"STUN-assisted connection failed (symmetric NAT likely)"**
- Your NAT type does not support hole-punching
- The proxy will automatically fall through to TURN relay or TCP tunnel

**Connection drops after TURN credential expiry**
- TURN credentials are time-limited (default 24 hours)
- Restart privycs-connect to fetch fresh credentials from the API
