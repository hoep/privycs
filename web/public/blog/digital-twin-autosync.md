# Digital Twins: Run the Same VPN Interface in Two Places Without the Drift

There is a class of VPN problem that no amount of careful clicking solves: the same interface, configured identically, running on two different agents. A hot standby in a second data centre. A regional mirror so clients in another country terminate locally. A staging box that has to track production peer-for-peer. The configuration is not hard to create once. The hard part is that it does not stay identical. Someone adds a peer to the primary on a Tuesday, forgets the mirror, and three weeks later a failover lands clients on a box that is missing half of them.

The honest industry answer to this has been "use configuration management" — render both interfaces from the same template, push with Ansible, hope nobody touches the box directly. That works until it does not, because the VPN dashboard *is* the tool people actually use, and the template is the thing they forget.

Digital Twins is the feature that makes "the same interface, in two places" a first-class object in Privycs instead of a discipline problem. You link a source interface to a managed clone on another agent, and the platform keeps the clone converged with the source — every peer, client, connection, and bypass rule — automatically, across all four protocols. This post is the full tour: what a twin is, how convergence actually works under the hood, where it is deliberately conservative, and the honest list of what it is not.

---

## The Problem: Two Places, One Source of Truth

Cloning an interface is already solved in Privycs — the interface migration system will copy a WireGuard server with all its peers, overlay providers, and routing rules onto another agent, re-homing addresses into the target subnet while preserving each host's identity. That is a one-shot operation. It produces a perfect copy at time *T*, and from *T+1* the two interfaces begin to diverge the moment anyone changes either one.

The interesting question is not "how do I copy this once" but "how do I keep this copy honest forever, while people keep using the dashboard normally." Three sub-problems fall out of that:

1. **Detecting change.** Something has to notice that a peer was added, edited, or removed on the source.
2. **Applying change safely.** The clone has to receive that change without anyone manually editing the clone — and without the clone's own state being writable, because a clone you can edit by hand is a clone that drifts.
3. **Deleting safely.** Add and update are forgiving; a missed update self-heals on the next pass. Delete is not forgiving. A delete propagated on a false signal removes a peer that should still exist. This is the part that has to be paranoid.

Digital Twins is the answer to all three, and the design is mostly about being conservative in exactly the right places.

---

## What a Digital Twin Is

A twin is a row. The `interface_twins` table records that a *clone* interface (on one agent) is a managed mirror of a *source* interface (on another), for a given protocol, with an `autosync` flag and last-sync status. There is no cross-table foreign key, because interface IDs live in three protocol-specific tables — the row carries the protocol to disambiguate.

Two properties make the row meaningful rather than decorative:

- **The clone is server-side read-only.** Every mutating handler in the gateway — peer create/update/delete, client, connection, bypass, the interface itself — calls a guard before applying a change. If the interface is a managed clone, the guard returns `409` and the change never happens. You cannot edit the clone by hand through the API or the UI. The source is the single point of change, by construction, not by convention.
- **Convergence is strictly one-directional.** Source to clone. There is no merge, no last-writer-wins, no bidirectional reconciliation to get subtly wrong. The clone is a projection of the source, and the only legitimate writer to the clone is the autosync engine itself.

That second point is why the design stays tractable. Most of the genuinely hard distributed-systems failure modes — split brain, conflicting concurrent edits, reconciliation loops — simply do not exist when the data flow is a one-way function and the destination is otherwise frozen.

---

## Creating a Twin: Clone, or Marry

There are two ways to get a twin, depending on whether the second interface exists yet.

**Clone onto another agent.** From the unified interface view (or the OpenVPN / IPSec views), "Add Digital Twin" runs the existing, tested migration path: it clones the source — every peer included — onto the target agent, re-homing addresses into the target subnet while preserving each host octet and IPv6 suffix, then records the twin link when the migration job completes. You get a working mirror and an active link in one action.

**Marry two existing interfaces.** If both interfaces already exist — say you built the standby by hand months ago — the Gap Analyzer lets you select the source and the existing target, set the autosync switch, and link them retroactively. No cloning happens; the existing interface simply becomes the managed clone from that point forward. The link is refused if the target is already someone else's clone, or is itself a twin source — twins are pairs, not chains.

The clone-lock guard reads the `interface_twins` table live on every mutation, so the instant the link row exists, the clone is frozen. There is no propagation delay on the lock itself.

---

## How Convergence Actually Works

This is the part worth understanding, because the design makes a specific bet: that the cheapest reliable way to keep two things converged is an event-driven fast path plus a periodic slow path that assumes the fast path will occasionally miss.

### The Event Engine, Wired in Exactly One Place

When you mutate a source interface — add a peer, edit a client, change a bypass list — the gateway needs to notice and schedule a reconcile of that interface's twins. The naive implementation sprinkles a "propagate" call into every one of the roughly twenty mutation handlers. That is twenty places to forget, twenty places for a future handler to be added without the call, twenty opportunities for a feedback loop.

Privycs wires it in exactly one place: the same guard that enforces the clone-lock. Every mutating handler already calls that guard with `(protocol, interfaceID)`. So the guard does double duty — if the interface is *not* a clone and the caller is *not* the autosync engine, it is by definition an allowed source-side mutation, and the guard schedules the propagate. One wiring point, every mutation site covered, no sprawl. And no loop: the engine writes the clone through direct internal service calls, never through the HTTP handlers, so it never re-enters the guard that would re-trigger propagation.

Propagation is debounced per twin. A bulk import that adds a hundred peers does not trigger a hundred reconciles; it triggers one, after the debounce window settles. The window is a tunable (`event_debounce_s`, default 10 seconds, minimum 2). The debounced reconcile adds missing entities on the clone via the multi-protocol clone path and, for WireGuard, synchronises matched peers in place. Entities that exist only on the clone are detected and flagged — more on that below.

### The Backstop: Assume the Fast Path Missed

Event-driven systems have one universal failure mode: the event is lost. The gateway restarts mid-debounce. A reconcile fails on a transient error. Someone changes the database out of band. If the event path were the only path, any of these would leave a twin silently diverged forever.

So there is a second path that assumes exactly this. The backstop worker wakes on an interval (default 15 minutes, minimum 5) and reconciles twins that the event path has *not* touched recently. It is deliberately modest:

- **Stale-only.** A twin reconciled by the event engine within the backstop interval is fresh; the backstop skips it. The backstop only does work the fast path did not.
- **Bounded.** At most `max_per_tick` twins per run (default 25), so a thousand-twin deployment degrades into "it takes a few ticks" rather than "the gateway stalls."
- **Non-overlapping.** The backstop and the event engine share a per-twin gate. If a twin is mid-reconcile on either path, the other path's attempt is a no-op rather than a concurrent double-write. The worker holds no lock itself; the gate is the single source of mutual exclusion, and it is the one piece of shared mutable state in the design that gets an explicit concurrency test.

The backstop stays resident even when disabled, so re-enabling it needs no restart. It is a safety net, not a scheduler — the event path is what makes twins feel instant; the backstop is what makes them *correct* when the event path was unlucky.

### Deleting Is the Hard Part

Add and update are idempotent and forgiving. If a reconcile adds a peer that was already there, nothing happens. If it updates a peer to a value it already has, nothing happens. A missed add self-heals on the next pass with zero consequence.

Delete is none of those things. Propagating a delete on a bad signal removes a peer that should still exist, and "self-heals on the next pass" is no comfort to the client that just got kicked. So delete propagation is the most conservative part of the whole feature, gated by three independent conditions that must *all* hold:

1. **Backstop only.** The bursty event path never deletes. Only the periodic, stale-only backstop does. This matters because it makes each confirmation a genuinely time-separated observation rather than a rapid-fire sequence of event reconciles that could all be wrong together.
2. **Confirmed over time.** A clone-only entity is removed only after it has been observed clone-only for `delete_confirm_passes` consecutive backstop ticks (default 2). If the entity reappears on the source in between — because the earlier observation was a transient listing miss — the counter resets. With defaults, a genuinely deleted source entity is removed from the clone roughly 15 to 30 minutes later. That latency is the price of not deleting things by accident, and it is the right trade.
3. **Through the tested path.** The removal does not reimplement deletion. It invokes the exact same per-protocol delete handler a manual delete uses — the one with the agent-side teardown, the two-phase soft-mark, the namespace cleanup — in-process, under the engine-writer context that exempts it from the clone-lock. No new fragile delete primitive was written; the most dangerous operation reuses the most tested code.

In-flight deletes are excluded from detection (a peer already marked for deletion is not re-counted as clone-only, so the agent command is never re-issued), and re-invocation is idempotent on every protocol. The result is a delete path that is slow on purpose and very hard to make remove the wrong thing.

---

## Per-Protocol Honesty

"All protocols" is true. As of v0.9.0.50 (May 2026) all three get add, update, and delete content parity — the depth and the agent-side mechanism differ per protocol, and that is what this section is for.

- **WireGuard / AmneziaWG** gets the full treatment via the per-peer synchroniser. Matched peers are synchronised in place — allowed-IPs, peer-networks, server-networks, bypass and excluded lists — with a host-identity-preserving address re-home into the clone's subnet. Add, update, and delete all converge with content parity.
- **IPSec** gets matched-connection field-level sync (16 columns covering remote-id, traffic selectors, connection actions, auth method, EAP identity, virtual IPs, peer networks), plus interface-level field sync for the crypto/timing knobs that drive swanctl (IKE/ESP proposals, lifetimes, DPD, NAT-T, PSK, push DNS/routes). Because strongSwan has no working incremental "edit one connection" agent command, the reconcile follows up with one re-deploy of the whole clone interface when anything actually changed — guarded by `IS DISTINCT FROM` so an idempotent reconcile costs zero swanctl writes.
- **OpenVPN** gets matched-client field-level sync (14 columns covering push_routes, iroute, ccd_config, push_reset, ifconfig_push_netmask, persistent_tunnel, client_type, country code, static_ip, user_id, expires_at, certificate revocation triplet). The reconcile then issues a per-client CCD update on the agent for each client whose fields actually diverged — incremental, no daemon restart. The clone's assigned VPN-pool IPs are NOT field-synced; they were re-homed at initial twin time and stay re-homed.

What is *not* in the field-sync depth, deliberately: PKI material (`certificate_pem`, `private_key_encrypted`, IPSec local-key, IPSec PSK on the connection row) — those propagate through the separate cert-clone / re-encrypt path when a cert is re-issued. And runtime state (byte counters, connection timestamps, runtime virtual_address bindings) is per-side observation, not source-of-truth config.

The line that *was* drawn before this release — "presence only for OpenVPN, field-sync only for IPSec, full only for WG" — is no longer the line. All three protocols converge on add, update, and delete. The mechanism each uses to land the change on the agent is the one that fits the protocol: per-peer synchroniser for WG, full swanctl re-deploy for IPSec, per-client CCD update for OpenVPN.

---

## Escape Hatches: Unlink and the Runtime Toggle

A managed object you cannot unmanage is a trap, not a feature. Two escape hatches exist, both reachable from the twin chip in the interface list and from the Gap Analyzer.

**Toggle autosync at any time.** Autosync is a property of the link, not a permanent decision made at creation. You can switch it off to freeze the clone at its current state while you investigate something, then switch it back on. No re-linking, no recreation.

**Unlink is release-only.** Unlinking removes the twin relationship row and nothing else. Because the clone-lock guard and the autosync dispatch both read that row live, deleting it instantly makes the clone a normal, editable interface again and stops sync — with zero teardown, no agent calls, and no data loss. The clone interface and every peer, client, and connection on it stay exactly as they were. "Unlink" means "stop managing this," not "destroy this." The destructive interpretation was considered and rejected; releasing a clone should never be the same gesture as deleting a server.

This also closes a usability hole that existed in the first cut: before the unlink and toggle endpoints, a linked interface was a dead end — re-linking returned a conflict, and there was no way to change autosync after the fact. Now the lifecycle is fully reversible.

---

## Settings and the Kill Switch

Every timing knob is a global, hot-tunable setting under Settings > Digital Twin Autosync, stored in a single-row table and read with a short cache and code-default fallback: the event master switch and debounce window, the backstop enable, interval, and per-tick cap, and the delete confirm-pass count. Changes take effect within seconds; nothing requires a restart.

There is also an out-of-band brake. Two environment variables can hard-disable the event engine or the backstop without database access, for the case where something is misbehaving and you want it stopped *now*, before you can even reach the settings page. The override is one-directional by design: an environment variable can only turn a subsystem off, never force one on that the settings have disabled. A kill switch that can also start things is not a kill switch.

---

## What This Is Not

Honesty about scope is the most useful section of any feature post.

- **It is not high-availability failover orchestration.** A twin keeps a second interface configuration-identical to the first. It does not detect that the primary died, it does not move clients, it does not manage VIPs or health checks or DNS failover. It makes the standby *correct* so that whatever failover mechanism you do have lands clients somewhere that actually works. The orchestration is yours; the configuration parity is ours.
- **Delete propagation is eventual, deliberately.** If you need a peer removed from the clone the instant it is removed from the source, this is the wrong tool — by design, removal waits for confirmation over multiple backstop passes. The latency is the safety mechanism, not a limitation to be tuned away to zero.
- **It is strictly one-directional.** Editing the clone is blocked, not merged. If you find yourself wanting to edit the clone, you want a different topology, not a twin.
- **PKI rotation is a separate flow.** A reissued certificate or a rotated PSK propagates through the cert-clone / re-encrypt path, not the autosync field engine. The field engine syncs the *configuration* — what the cert is allowed to do, where it routes — not the cryptographic material itself. This keeps secret rotation an explicit, audited action rather than a silent autosync side-effect.
- **VPN-pool IP re-home is initial-only on the IP fields themselves.** When a twin is first created, the clone's interface address and per-peer/per-client assigned IPs are arithmetically re-homed into the clone's subnet, preserving each host octet. Ongoing field-sync does not re-home a *changed* source IP into the clone subnet — the assigned_ip columns are intentionally not in the field-sync list. If you renumber a peer or client on the source, the clone's matched entity keeps its original re-homed IP. Re-syncing assigned IPs across subnets is a non-trivial arithmetic step that has not been collapsed into autosync to keep the engine boring.

None of these are accidents. Each is a place where the conservative choice was the correct one, and the feature is more trustworthy for drawing the lines explicitly.

---

## Summary

Digital Twins turns "the same interface, running in two places, staying identical forever" from a configuration-management discipline into a managed object. A source interface drives a read-only clone on another agent. An event engine, wired into the single guard that every mutation already passes through, propagates add and update changes within seconds, debounced and loop-free. A stale-only backstop assumes the event path will occasionally miss and quietly fixes it, bounded and non-overlapping. Deletion — the one operation that cannot be casual — is backstop-only, confirmed across multiple time-separated passes, and routed through the exact delete code a human would trigger, never a reimplementation. Autosync is reversible at runtime, unlink is non-destructive, and every timing knob is tunable live with an out-of-band kill switch behind it.

The whole design is an exercise in being forgiving where forgiveness is free and paranoid where it is not. That is usually what "keeps working in production" looks like.
