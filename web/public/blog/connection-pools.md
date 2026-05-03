# From 600 Configs to One Click: Connection Pools in the Privycs Desktop Client

Anyone who has used a commercial VPN service knows the moment. You pay for the subscription, and they hand you a download link to a `.zip` file with six hundred WireGuard configs inside. Each is named with a numeric index and possibly a region tag — `vpn-001.conf`, `vpn-042.conf`, `vpn-118.conf`. Six hundred files. Each one is a single-server tunnel with a different exit IP. The provider's official client just hides them all behind a server picker, but if you want to use the configs with anything else — a router, a home server, a custom client — you are on your own with a directory full of nearly-identical filenames.

You can import them one at a time into the WireGuard app and click through them every time you want a different exit. Or you can write some shell glue. Or you can shrug and just use one of them forever, defeating the point of paying for hundreds of locations.

The Privycs Desktop Client takes a different angle. The `.zip` file is the input. One drop on the **Add Pool** drop zone, and the six hundred individual configs collapse into a single virtual connection — a **Connection Pool**. The Pool wraps all the endpoints, picks one by policy at connect time, and presents itself in the rest of the UI as if it were a single connection. The complexity of the underlying server fleet is hidden behind one button.

This post walks through what Pools are, the three policies that drive them, the pre-warm + slot alternation tricks that make rotation feel snappier than a manual click, and the resilience layer that keeps the rotator working even when individual servers in the pool go dark.

---

## What a Pool actually is

Internally, a Pool is just a struct:

```go
type Pool struct {
    ID              string
    Name            string
    Policy          PoolPolicy
    Members         []*PoolMember
    Rotation        PoolRotation
    RestrictRegions []string
    ActiveMemberID  string
    PendingMemberID string
    ActiveSlot      string  // "A" or "B" — alternates per rotation
}

type PoolMember struct {
    ID         string
    Name       string
    Config     *ProtocolConfig
    Country    string  // ISO 3166-1 alpha-2
    Region     string  // continent-level
    Active     bool
    Unreachable bool
    LastUnreachable time.Time
}
```

Pools live next to regular saved connections. You can have a single corporate WireGuard connection for work and a 600-member commercial-provider Pool for everything else, side by side. The picker shows them in the same list with a Pool icon to disambiguate.

Each member is a complete config — its own keys, its own server, its own DNS settings. Nothing is sent back to the provider, nothing is synced server-side, and no third party gets to see which member you connected to. The whole rotation engine runs on your laptop.

---

## Three policies, three personalities

A Pool's policy is the rule the rotator uses to pick "the next member" out of the eligible set. There are three of them, and each is suited to a different threat model.

### Geo-Nearest: pick the closest, optimise for latency

Geo-Nearest picks the member whose country code matches yours. If no exact-country match exists, it falls back to your continent. If that is also empty, it picks at random.

The user's country gets detected once at app start via DoH (DNS-over-HTTPS, no IP leak to a third-party API) and cached. You can override it manually under the Pool's settings — useful when you want Geo-Nearest to think you are somewhere else, e.g. for testing geo-restricted content from a server near the geofence.

The "nearest" approximation is coarse. We do not have pre-VPN latency telemetry to every endpoint, so we cannot tell you that a member 80 ms away is faster than one 95 ms away — that would require pinging hundreds of servers from the user's machine, which generates a lot of UDP traffic and breaks privacy. Country-code match is the strongest free signal that an offline GeoIP database can give. Most users care about "European server when I am in Europe" rather than which specific country, and Geo-Nearest does that well.

### Random: a different exit every connect

Random picks a uniformly random member from the eligible set every time you click Connect. Fresh exit IP per session, no rotation timer, no cache. We use `crypto/rand` rather than the default math random because math/rand without a seed produces the same sequence across program runs, which means the first connect after every app restart would land on the same member — not what users expect from "random".

Random is the simplest policy and the right pick when you want session-level diversity but do not need ongoing rotation while connected.

### Round-Robin: rotate on a timer, never two regions in a row

Round-Robin is where the engineering gets interesting. It picks a member in a region different from the previous connect, on a configurable timer, and keeps doing that for as long as the tunnel is up. The default rotation interval is 30 minutes; presets cover 5 / 10 / 15 / 30 / 60 / 120 minutes plus a free-form **Custom** field for arbitrary values like 7 minutes or 2.5 hours.

The first pick — when there is no previous member — starts at the user's home region rather than alphabetically. Without this, "rotate to a different region than last time" plus alphabetical sort would mean a user in Vienna gets connected to Africa first (the first region alphabetically), then Asia, then Europe, then North America, before coming back. Each tick crosses oceans and adds 100+ ms of latency. Home-region first means the rotation pinballs around your continent for the typical case and only crosses to other continents if you explicitly opt in.

You can also restrict rotation to a subset of regions explicitly — `["Europe"]` confines the rotator to European exits, `["Europe", "North America"]` widens to two continents, and so on. The default region restriction for new pools is the user's home region only; widening is opt-in.

---

## Pre-warm: the trick that makes rotation feel instant

Naïve Round-Robin, written by someone implementing it for the first time, looks like this:

```
on rotation tick:
  pick next member
  disconnect current tunnel
  write new .conf to disk
  install OS service / wg-quick up
  wait for handshake
  done
```

That sequence takes 4-8 seconds wall-clock, all of it after the tick fires. The user clicks Connect → connects to a server in country A → 30 minutes later their browser stalls for 5 seconds → reconnects to a server in country B. The latency is on the user's tab.

Privycs runs a **pre-warm** step 60 seconds before the scheduled tick. The work done at pre-warm time is everything that does not require teardown of the current tunnel:

```
60 seconds before rotation:
  pick next member (using the same policy)
  run reachability probe (DNS + TCP-Dial)
  if probe fails, mark unreachable, pick another (up to 3 attempts)
  persist as PendingMemberID
  write the .conf to disk under "next slot" filename
  emit pool:prewarm event so UI shows "Next: <member>"
```

When the rotation tick fires, the work left is:

```
on rotation tick:
  disconnect current tunnel
  install OS service from already-written .conf
  wait for handshake
  done
```

The disk write is gone from the critical path. The picker is gone from the critical path. The probe is gone from the critical path. What remains is the unavoidable kernel work — disconnect plus install plus handshake — which on a healthy network is under a second. The user's browser does not stall.

The pre-warm hint also surfaces in the UI: the Pool indicator on the Connect screen shows the current member with country flag and identifier, and once pre-warm fires, an amber "Next: ..." line appears below it with the upcoming flag and identifier. So you can see what is coming a minute ahead, with country flags rendered via inline SVG before the name.

---

## Slot alternation: how A and B keep the OS happy

Pre-writing `.conf` for the next member naïvely would mean overwriting the currently-active config file. On Windows, the WireGuard tunnel service holds the file open while the tunnel is up — overwriting it from another process can corrupt state. On Linux it is more permissive, but `wg-quick` reads the file at install time, so a partial write during the tick still has a race window.

The fix is **slot alternation**. Each Pool keeps an `ActiveSlot` field with values `"A"` or `"B"`. Each rotation uses the opposite of the current slot:

```
Pool "My Pool" pool ID 7f3a92b1
  slot A: privycs-pool-7f3a92b1-A.conf  ← currently UP
  slot B: privycs-pool-7f3a92b1-B.conf  ← pre-write target

  rotation tick:
    install slot B (writing fresh OS service entry)
    bring slot A down
    flip ActiveSlot to "B"

  next rotation:
    write next member to slot A (the now-inactive one)
    install slot A
    bring slot B down
    flip ActiveSlot back to "A"
```

The currently-active config file is never touched while the tunnel is up. The OS service registry has a clean uninstall-then-install transition rather than a re-install with the same name (which on Windows often hits "service already exists" races). And rotations alternate filenames so neither file accumulates leftover state.

The user sees nothing of this. It is a deterministic two-bucket trick that solves a class of races that otherwise looked like flaky reconnects.

---

## Auto-restore: the Pool that survives a restart

Earlier versions did not persist the active Pool ID across app restarts. You would activate your "Round-Robin Europe" pool, close the app, reopen it the next morning, and land on a generic "select a connection" screen. Then click your way back to the same pool. Mildly annoying, repeated every day.

The active Pool ID is now persisted in `pools.json`. At startup, the client reads the file synchronously, restores the ID, hydrates the Pool indicator card on the very first Vue frame using a `BootstrapState` snapshot, and you land directly on Connect with the same pool selected and the same active member showing. If the active member is missing (deleted from the pool, or the file was edited), the client falls back to a fresh pick instead of refusing to render.

The `pool:bootstrap` event also fires from the Go side at app startup with the snapshot payload, so the frontend's `main.ts` listener can hydrate the store *before* any view mounts. Two redundant paths — synchronous fetch and event push — race to populate the UI; whichever lands first wins, the other is a no-op. Race-resilient, no flicker.

---

## When things go wrong: three layers of resilience

VPN servers go down. Sometimes for maintenance, sometimes because a regional hub is overloaded, sometimes because the provider rotated keys without telling anyone. A pool of 600 members will, on any given day, contain a few that are not actually reachable. Naïve rotators just connect to one, sit there with a half-broken tunnel, and leave the user offline until the next manual click.

Privycs has three resilience layers, each catching a different failure mode.

### Layer 1: Pre-warm probe

When pre-warm picks the next member 60 seconds ahead of the tick, it also runs a probe:

```
1. DNS resolution against the endpoint host (2s timeout)
2. TCP-Dial against host:443 (1s timeout)
3. TCP-Dial against host:80  (1s timeout)
```

Worst-case latency for a pessimistic probe: 4 seconds. Pre-warm has 60 seconds of slack, so even three sequential probes of three members fit comfortably. If the probe fails on all common ports, the member is marked unreachable and the next candidate is picked, up to three picks per pre-warm cycle.

The probe is not exhaustive — it cannot tell you that the WireGuard daemon on port 51820 is healthy, only that *something* is responding on the host. We considered ICMP ping (blocked by many providers, requires admin on Windows) and a real WireGuard handshake probe (200+ lines of crypto code), and concluded TCP-Dial is the right cost-coverage trade-off. The next layer catches what the probe misses.

### Layer 2: Connect-retry loop

When the rotation tick fires and `connectToPoolMember` is called, the failure path is now a loop, not a return:

```go
for attempt := 0; attempt < maxConnectAttempts; attempt++ {
    member := PickMemberExcluding(pool, country, attempted)
    if member == nil { break }
    attempted = append(attempted, member.ID)

    if err := connectToPoolMember(member); err != nil {
        markMemberUnreachable(pool, member, err.Error())
        continue  // try the next member
    }
    // ... handshake check follows ...
    return nil  // success
}
return fmt.Errorf("all %d attempts failed: %w", len(attempted), lastErr)
```

Up to three members are tried per rotation cycle. Each `Up()` failure marks the member as unreachable in `pools.json` and the policy picks again, excluding the already-failed IDs. The user does not see anything during this — the rotator runs in a goroutine, the only visible sign is that the Pool indicator updates to the eventually-successful member rather than the originally-picked one.

### Layer 3: Handshake health-check

WireGuard is connectionless. `wg-quick up` succeeds even when the remote peer is dead, because the client just installs a kernel device and writes routing rules — no actual packets are exchanged at install time. A naïve "did Up() return nil?" check passes for a tunnel that will never carry traffic.

After a successful `Up()` for WireGuard members, the client polls the `latest-handshake` field every 500 ms for up to 5 seconds:

```go
deadline := time.Now().Add(5 * time.Second)
for time.Now().Before(deadline) {
    if !wg.LatestHandshake().IsZero() {
        return true  // healthy
    }
    time.Sleep(500 * time.Millisecond)
}
return false  // peer never responded
```

A non-zero handshake within five seconds means the remote peer responded — healthy. Zero after timeout means the local tunnel installed but the server is dead, so the tunnel is torn down, the member is marked unreachable, and the retry loop continues to the next candidate.

The 500 ms poll interval (rather than a flat `time.Sleep(5*time.Second)`) means a healthy peer's handshake is detected with average latency of ~250 ms instead of always 5 seconds. Healthy rotations feel instant; only the bad-server case spends the full timeout.

---

## TTL and all-unreachable reset: keeping the pool usable

Once a member is marked `Unreachable=true`, it stays out of rotation. If we left it that way forever, a transient outage during a 30-minute commute would slowly turn a 600-member pool into a 200-member pool by Monday. The flag carries a 30-minute TTL: any `EligibleMembers()` call that sees an `Unreachable` member with a `LastUnreachable` timestamp older than 30 minutes silently clears the flag in place. Members rehabilitate themselves the next time they would have been considered. No periodic sweeper goroutine, no extra disk I/O, just a lazy clear that costs one `time.Since` check per member per pick.

The harder case is "every member got marked unreachable in the last few seconds because the user's WiFi died". Without protection, the next pick would return nil and the rotator would log an error and stop. Instead, when `EligibleMembers()` finds the filtered list empty, it does an all-unreachable reset:

```
if filtered list is empty:
  for each region-eligible member (ignoring unreachable):
    flip Unreachable to false
  return them
```

The assumption: a fully-empty pool almost always means *local* network is broken, not that all 600 individual servers in three continents are simultaneously dead. Resetting the flags keeps the pool usable when the user's network comes back. If the network is genuinely still broken, the next rotation's connect attempt fails again and the flags get set again — no harm done, no infinite-loop risk.

This pattern also rescues the user from laptop-sleep-resume cycles, where the network briefly looked like "everything fails" during the wake transition.

---

## What the user actually sees

Most of the engineering above is invisible. The user-facing surface is small and intentional:

- The Pool indicator on the Connect screen shows the active Pool name, its policy short-name ("Round-Robin"), the current member with country flag, and — for Round-Robin — a live countdown to the next rotation
- 60 seconds before rotation, an amber "Next: ..." line appears under the current member with the upcoming flag and identifier
- In the Pool detail view, members with `Unreachable=true` get an amber **Unreachable** badge and a slight row tint, with a header counter ("12 unreachable") and a **Reset all** link to manually clear the flags
- The Pool Edit modal lets you change name, policy, rotation interval (presets or custom), country override, and region restriction list — changes propagate live without restarting the tunnel
- An import progress toast surfaces work during `.zip` extraction so a 600-member archive does not look like the app froze

Everything else — slot alternation, pre-warm probe, retry loop, handshake check, TTL, all-unreachable reset — runs silently under the hood. Per the explicit design choice: **silent recovery**. If a single rotation has to walk through three members to find one that works, the user sees only the final connected one. The rotator does not pop up a toast saying "I rejected two servers for you". That decision was deliberate, because the alternative — surfacing every transient failure — is noise that erodes trust in the app rather than building it.

---

## How it compares to the obvious alternative

A user with a 600-config archive could write 30 lines of bash:

```bash
configs=( /opt/vpn/*.conf )
random_config="${configs[RANDOM % ${#configs[@]}]}"
sudo wg-quick up "$random_config"
# rotate every 30 minutes via cron
```

Privycs replaces the bash with a UI, but the more interesting differences are the things bash cannot do without significant additional work:

| What bash cannot do without 100+ extra lines | What Privycs does by default |
|--------|--------------|
| Pick by country | Geo-Nearest with home-region detection |
| Probe before connect | Pre-warm DNS + TCP probe |
| Recover from a dead server in <1 second | Three-layer retry with handshake check |
| Show a live countdown | Pool indicator with rotation timer |
| Avoid disk-write race during rotation | Slot A/B alternation |
| Restore active member after reboot | `pools.json` persistence + bootstrap event |
| Cross-platform (Windows + macOS + Linux) | Native binaries, single Go codebase |

Bash is fine for one machine that the same person admins. Pools are aimed at users who want the recovery, the speed, the visibility — and want it cross-platform without becoming an amateur sysadmin.

---

## What's next

Connection Pools are still evolving. A few things on the roadmap:

- **OpenVPN/IPSec handshake equivalents.** Today's handshake-check is WireGuard-specific — the layer-2 protocol-level "did the peer respond" signal does not exist in OpenVPN's `Up()` semantics in the same form. We trust OpenVPN's own auth-failure to fire fast, but a deeper post-connect health check for non-WG protocols is a fair ask.
- **Per-pool DNS override.** A Pool with members in many countries might want a global DNS server (e.g. a privacy-focused recursor) rather than each member's pushed DNS. Currently DNS is per-config; a Pool-level override would simplify the privacy story.
- **Health-history visualisation.** The unreachable badges show *current* state; the next iteration could show a small sparkline of "last 24h reachability per member" so users can see which members in their pool tend to flake.

Pools are now the most-engineered subsystem in the desktop client — more lines of code than any single protocol implementation. They started as "import a zip and pick one" and grew into a small distributed-systems problem in miniature. The reward is that a user who pays for a many-server VPN service gets something most providers' own clients do not give them: a smart picker, transparent rotation, real recovery, and the option to leave the official client behind entirely.

The next time you click Connect on a Pool, six hundred servers are quietly competing to be the one you actually use. The probe filters the dead, the policy picks the appropriate, the slot machinery prepares the file, the handshake gates the success, and the resilience loop catches what slips through. All of it under a single shield button.

---

*Connection Pools are available in the Privycs Desktop Client v0.9.11+. The features described here landed across v0.9.11.0 through v0.9.11.34 — see the [Desktop Client documentation](/docs/desktop-client) for the full version-by-version changelog.*
