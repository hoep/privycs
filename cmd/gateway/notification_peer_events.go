package main

// Peer-level connect/disconnect notifications (WireGuard / AmneziaWG).
//
// Until now only whole-agent heartbeat loss produced a notification; an
// individual peer going offline was silent. These fire on the agent's
// peer_connected / peer_disconnected edge events, reusing the existing
// NotificationDispatcher and the per-source FlappingDetector so a roaming client
// that flaps on/off is suppressed rather than spamming.
//
// Opt-in: the events carry their own notification category (peer_status), so a
// user only receives them after enabling "Peer Connect/Disconnect" for a channel
// in notification settings. An unset category defaults to off (notifyUser only
// sends when the per-channel category key is present and true, except for Critical
// events, which these are not). No global switch, no migration.

// notifyPeerStateChange dispatches a peer connect/disconnect notification unless
// suppressed by the flapping detector. Safe to call from a goroutine; it performs
// DB work (flap tracking) and must not run on a hot lock-holding path. Whether any
// user actually receives it is decided per-channel by the peer_status category
// preference inside the dispatcher.
func (g *Gateway) notifyPeerStateChange(agentID, interfaceName, peerName, peerPublicKey string, connected bool) {
	if g.notificationDispatcher == nil || g.healthMonitor == nil || peerPublicKey == "" {
		return
	}

	eventType := EventPeerDisconnected
	if connected {
		eventType = EventPeerConnected
	}

	// Per-peer flapping suppression: sourceType "peer", sourceID = public key.
	if g.healthMonitor.shouldSuppressFlapping(peerPublicKey, "peer", string(eventType)) {
		return
	}

	if connected {
		g.notificationDispatcher.Dispatch(CreatePeerConnectedEvent(agentID, interfaceName, peerName, peerPublicKey))
	} else {
		g.notificationDispatcher.Dispatch(CreatePeerDisconnectedEvent(agentID, interfaceName, peerName, peerPublicKey))
	}
}
