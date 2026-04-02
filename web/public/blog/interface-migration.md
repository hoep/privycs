# Moving VPN Clients Between Servers Without Downtime

Server migrations are one of the most anxiety-inducing operations in VPN management. You have 50 clients connected to a WireGuard interface on Server A. You need to move that interface to Server B. Every client has routing rules, bypass networks, exit assignments, and pool memberships. A manual migration means recreating all of that from scratch -- and hoping you do not miss anything.

Privycs handles this with a single dialog. Select an interface, choose the target server, pick between move and clone, and the platform transfers everything: peers, routing rules, bypass networks, pool assignments, and overlay provider references. The operation takes seconds, and you can preview exactly what will happen before committing.

---

## Move vs Clone

**Move** transfers the interface and all its data to the target server. The source interface is deleted after successful transfer. Use this when decommissioning a server or rebalancing load between agents.

**Clone** creates a copy of the interface on the target server while keeping the original intact. Peers are duplicated with new keys generated for the clone. Use this when expanding to a new server and wanting identical configuration.

Both operations preserve the complete configuration graph: every peer, every routing rule, every bypass network, every pool assignment.

---

## What Gets Transferred

The migration is not a simple database copy. It is a structured operation that understands the relationships between entities.

**Peers** are the core of any interface. Each peer's configuration -- public key, allowed IPs, endpoint, keepalive, DNS settings, country, city -- is transferred intact. For clone operations, new WireGuard key pairs are generated because two interfaces cannot share the same public key.

**Routing rules** define how each peer's traffic is routed through exit points. These rules reference exit peers by public key, certificate CN, or connection name rather than by database ID. During migration, rules are remapped to match the corresponding exits on the target server.

**Bypass networks** define split-tunnel exceptions for each peer. These are network-level configurations (CIDRs) that are independent of the server, so they transfer directly.

**Pool assignments** link the interface to exit pools. The migration copies these assignments to the target, maintaining priority and weight settings.

**Overlay provider references** connect client interfaces to their provider interfaces. If the target server has a matching overlay provider, the migration updates the reference. If not, it warns you during the preview.

---

## The Preview Step

Before any data moves, the migration dialog shows a complete preview. You see:

- Total peers that will be transferred
- Routing rules that will be remapped
- Bypass networks that will be copied
- Pool assignments that will be created
- Overlay provider status on the target server

If the target server lacks a matching overlay provider, the preview warns you. You can still proceed -- the interface will work without a provider, but routing will need manual configuration afterward.

---

## Provider-Aware Migration

Overlay client interfaces have a relationship with their provider interface. wgShield1 on Server A might be linked to wgVPNProviders1 on Server A. When you move wgShield1 to Server B, the migration needs to find wgVPNProviders2 on Server B and update the reference.

This happens automatically. The migration service looks for an overlay_providers interface on the target agent. If one exists, the overlay_provider_interface_id is updated to point to it. If multiple providers exist, you select the target provider in the migration dialog.

For clone operations, this is especially important. The cloned interface on Server B should reference Server B's provider, not Server A's. The migration handles this without manual intervention.

---

## Rollback Safety

Every migration runs inside a database transaction. If any step fails -- peer creation, routing rule remapping, pool assignment -- the entire operation rolls back. The source interface remains untouched, exactly as it was before you clicked "Migrate."

For move operations, the source interface is only deleted after all target operations succeed. There is never a moment where the interface exists on neither server or on both servers simultaneously.

---

## When to Use Migration

**Server decommissioning.** Move all interfaces off a server before shutting it down. Each interface carries its full configuration to the new home.

**Load rebalancing.** One server has 200 clients, another has 20. Move an interface to distribute load more evenly.

**Geographic expansion.** Clone an interface configuration to a new server in a different region. Clients in that region connect to the closer server with identical settings.

**Testing.** Clone a production interface to a staging server. Test configuration changes without affecting production clients.

The migration dialog is available from the Unified Interfaces view. Select any interface, click the migration icon, and the guided process handles the rest.
