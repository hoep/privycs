package main

// Command handlers for the interface-migration rollback path.
//
// When a WireGuard twin/move migration fails part-way through, the gateway's
// MigrationService rolls the target agent back (cmd/gateway/interface_migration_rollback.go:12).
// The rollback sends two commands in sequence:
//
//	stop_wireguard_interface  -> take the half-migrated interface down
//	delete_wireguard_config   -> remove what the migration put on this host
//
// ...and only then deletes the DB rows. Until now the second command had no
// case label anywhere in cmd/agent, so it fell through executeCommand's switch
// to the default branch and came back as "Unknown command". The gateway
// discards that reply ("_, _ ="), so a failed migration's rollback silently
// left the .conf -- and the enabled wg-quick@<iface> unit -- on the target
// agent forever, with the DB rows gone and no record that it was ever there.

// deleteWireguardConfigCommand removes a rolled-back WireGuard interface from
// this host: config file plus any enabled autostart unit.
//
// It deliberately DELEGATES to deleteWireguardInterface rather than
// reimplementing a narrower "delete only the .conf" variant, for two reasons:
//
//  1. The rollback's intent is that the migration leaves NOTHING behind -- its
//     own log line reads "stopped and deleted interface". Removing the .conf
//     while leaving the wg-quick@<iface> systemd unit enabled would plant a
//     landmine: the unit stays enabled and fails on the next boot, pointing at
//     a config that no longer exists. deleteWireguardInterface disables it.
//
//  2. deleteWireguardInterface (websocket_agent_wireguard.go:572) is already
//     the single, working implementation of this teardown and is idempotent
//     exactly where a rollback needs it to be: it ignores `wg-quick down`
//     failures (the interface is already down -- the rollback just stopped it),
//     and it tolerates an absent config file (os.IsNotExist). A second
//     implementation would drift from the first the moment either changed.
//
// It fails LOUDLY: deleteWireguardInterface returns Success:false when the
// interface name is missing or invalid, and when the config file exists but
// cannot be removed. This handler never reports success for work it did not do.
func (w *WebSocketAgent) deleteWireguardConfigCommand(args map[string]interface{}) *CommandResult {
	return w.deleteWireguardInterface(args)
}
