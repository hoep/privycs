package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// Guaranteed delivery of client routing and access rules.
//
// Every routing command for a client passes through
// dispatchOverlayRoutingCommandsAsync, so the guarantee is installed there once
// rather than at each of the eleven call sites across the WireGuard, OpenVPN and
// IPSec paths. The sequence is:
//
//	1. record the intent as outstanding, BEFORE dispatching
//	2. dispatch, retrying transport failures and timeouts
//	3. on the agent's acknowledgement, mark it applied
//	4. otherwise leave it outstanding, so a reconnecting agent is handed it again
//
// Step 1 is what makes the rest possible. Without a durable record, a command
// lost in flight is simply forgotten and the client silently keeps stale rules.

// routingIntentTimeout bounds the bookkeeping queries. They are small writes on
// an indexed key; a slow database must not hold up the dispatch goroutine.
const routingIntentTimeout = 5 * time.Second

// routingIntentMaxAttempts caps how often one intent is re-dispatched before it
// is handed to the dead-letter queue. Without a cap, an intent for a client that
// can never accept it (a removed interface, a permanently rejected rule) would
// be replayed on every single agent reconnect forever.
const routingIntentMaxAttempts = 10

// intentClientID reads a client identifier that may have arrived as a native int
// (built in Go) or a float64 (round-tripped through JSON).
func intentClientID(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n != 0
	case int64:
		return int(n), n != 0
	case float64:
		return int(n), n != 0
	}
	return 0, false
}

// routingIntentIdentity derives which client a command is for.
//
// The three protocols name their client differently, and each key appears only
// on its own paths:
//
//	client_id + client_protocol   OpenVPN
//	connection_id                 IPSec  (an ipsec_connections row)
//	peer_id                       WireGuard
//
// Getting this wrong is not cosmetic in either direction. An unrecognised key
// means the protocol silently gets no intents at all and keeps the old
// best-effort behaviour; a key mapped to the wrong protocol records an intent
// under an identity that no reconciliation can ever match.
//
// Commands that name no client are dispatched without an intent: an obligation
// that cannot be attributed to a client cannot be reconciled for one either, and
// inventing an identity would produce rows nothing could ever satisfy.
func routingIntentIdentity(args map[string]interface{}) (clientID int, protocol string, ok bool) {
	if id, found := intentClientID(args["client_id"]); found {
		proto, _ := args["client_protocol"].(string)
		if proto == "" {
			// Only the OpenVPN paths set client_protocol. A bare client_id comes
			// from the WireGuard peer path.
			proto = "wireguard"
		}
		return id, proto, true
	}
	if id, found := intentClientID(args["connection_id"]); found {
		return id, "ipsec", true
	}
	if id, found := intentClientID(args["peer_id"]); found {
		return id, "wireguard", true
	}
	return 0, "", false
}

// routingIntentsRepo builds the repository on demand, mirroring how the other
// per-feature repositories in this package are used. Returns nil when there is
// no usable database, so callers degrade to the previous best-effort behaviour
// instead of failing the dispatch.
func (g *Gateway) routingIntentsRepo() *ClientRoutingIntentsRepository {
	if g == nil || g.connectionPool == nil {
		return nil
	}
	repo, err := NewClientRoutingIntentsRepository(g.connectionPool)
	if err != nil {
		return nil
	}
	return repo
}

// recordRoutingIntent stores the obligation before the command goes out and
// returns the digest identifying it. An empty digest means no intent was
// recorded and the later bookkeeping calls are no-ops.
func (g *Gateway) recordRoutingIntent(agentID string, cmd map[string]interface{}) string {
	repo := g.routingIntentsRepo()
	if repo == nil {
		return ""
	}
	cmdName, args := overlayRoutingCommandArgs(cmd)
	clientID, protocol, ok := routingIntentIdentity(args)
	if !ok || cmdName == "" {
		return ""
	}
	_, hash, err := hashIntentArgs(args)
	if err != nil {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), routingIntentTimeout)
	defer cancel()
	if err := repo.Record(ctx, agentID, clientID, protocol, cmdName, args); err != nil {
		// The dispatch still proceeds. Losing the bookkeeping degrades the
		// guarantee to the old best-effort behaviour; refusing to dispatch would
		// turn a bookkeeping outage into a routing outage, which is worse.
		logger.Warning("[RoutingIntent] could not record intent for agent %s client %d (%s): %v",
			agentID, clientID, cmdName, err)
		return ""
	}
	return hash
}

// settleRoutingIntent records the outcome of a dispatch.
func (g *Gateway) settleRoutingIntent(agentID string, cmd map[string]interface{}, hash string, dispatchErr error) {
	if hash == "" {
		return
	}
	repo := g.routingIntentsRepo()
	if repo == nil {
		return
	}
	cmdName, args := overlayRoutingCommandArgs(cmd)
	clientID, protocol, ok := routingIntentIdentity(args)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), routingIntentTimeout)
	defer cancel()

	if dispatchErr == nil {
		if err := repo.MarkApplied(ctx, agentID, clientID, protocol, cmdName, hash); err != nil {
			logger.Warning("[RoutingIntent] could not mark intent applied for agent %s client %d (%s): %v",
				agentID, clientID, cmdName, err)
		}
		return
	}

	if err := repo.MarkFailed(ctx, agentID, clientID, protocol, cmdName, hash, dispatchErr.Error()); err != nil {
		logger.Warning("[RoutingIntent] could not mark intent failed for agent %s client %d (%s): %v",
			agentID, clientID, cmdName, err)
	}
	logger.Warning("[RoutingIntent] agent %s still owes client %d (%s): %v -- it will be re-sent when the agent reconnects",
		agentID, clientID, cmdName, dispatchErr)
}

// ---------------------------------------------------------------------------
// Reconnect reconciliation
// ---------------------------------------------------------------------------

// ReconcileRoutingIntentsForAgent re-dispatches everything an agent still owes.
//
// Triggered by the agent (re)connecting, deliberately NOT on a timer: a periodic
// routing reconciler has taken production down here before, and a connect is
// both the moment the debt can actually be settled and a natural rate limit.
//
// It is purely additive. It re-sends intents the agent has not confirmed and
// never removes agent-side state for being absent from the desired set -- a
// reconciler that deletes on absence destroys live routing whenever its own view
// is incomplete.
func (g *Gateway) ReconcileRoutingIntentsForAgent(agentID string) {
	repo := g.routingIntentsRepo()
	if repo == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	outstanding, err := repo.ListOutstandingForAgent(ctx, agentID)
	if err != nil {
		logger.Error("[RoutingIntent] could not list outstanding intents for agent %s: %v", agentID, err)
		return
	}
	if len(outstanding) == 0 {
		logger.Debug("[RoutingIntent] agent %s reconnected with no outstanding routing intents", agentID)
		return
	}

	logger.Info("[RoutingIntent] agent %s reconnected owing %d routing intent(s) -- re-sending", agentID, len(outstanding))

	go func() {
		for i := range outstanding {
			intent := outstanding[i]

			// A client that no longer exists cannot be owed anything. Checking
			// here rather than at each delete site covers all three protocols and
			// any deletion path written later, including ones that forget to clean
			// up after themselves.
			sweepCtx, sweepCancel := context.WithTimeout(context.Background(), routingIntentTimeout)
			gone := !repo.ClientStillExists(sweepCtx, intent.ClientID, intent.ClientProtocol)
			if gone {
				if err := repo.DeleteIntent(sweepCtx, intent.ID); err != nil {
					logger.Warning("[RoutingIntent] could not drop intent %d for removed %s client %d: %v",
						intent.ID, intent.ClientProtocol, intent.ClientID, err)
				} else {
					logger.Info("[RoutingIntent] dropped intent for removed %s client %d on agent %s",
						intent.ClientProtocol, intent.ClientID, agentID)
				}
			}
			sweepCancel()
			if gone {
				continue
			}

			// An intent that has resisted this many attempts is not going to
			// succeed by being repeated on every reconnect. Hand it to the
			// dead-letter queue, which owns slow retries and operator visibility.
			if intent.Attempts >= routingIntentMaxAttempts {
				g.deadLetterRoutingIntent(intent)
				continue
			}

			cmd := map[string]interface{}{"command": intent.Command, "args": intent.Args}
			err := g.sendOverlayRoutingCommandWithRetry(agentID, cmd)
			g.settleRoutingIntent(agentID, cmd, intent.ArgsHash, err)
			if err != nil {
				g.reportOverlayRoutingFailure(agentID, cmd, err)
				continue
			}
			logger.Info("[RoutingIntent] settled %s for client %d on agent %s (outstanding since %s)",
				intent.Command, intent.ClientID, agentID, intent.DesiredAt.Format(time.RFC3339))
		}
	}()
}

// deadLetterRoutingIntent hands a stuck intent to the dead-letter queue, whose
// retry worker already runs. Until now nothing on this path enqueued anything,
// which is why that queue sat empty while routing commands were being lost.
func (g *Gateway) deadLetterRoutingIntent(intent ClientRoutingIntent) {
	logger.Error("[RoutingIntent] %s for client %d on agent %s failed %d times -- moving to the dead-letter queue (last error: %s)",
		intent.Command, intent.ClientID, intent.AgentID, intent.Attempts, intent.LastError)

	if g.commandTracker == nil {
		return
	}
	dlq := g.commandTracker.DeadLetterQueue()
	if dlq == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), routingIntentTimeout)
	defer cancel()

	entry := NewDeadLetterQueueEntry(
		uuid.New(),
		intent.Command,
		intent.AgentID,
		"system",
		fmt.Sprintf("routing intent for client %d (%s) unapplied after %d attempts: %s",
			intent.ClientID, intent.ClientProtocol, intent.Attempts, intent.LastError),
	)
	if err := dlq.AddFailedCommand(ctx, entry); err != nil {
		logger.Error("[RoutingIntent] could not enqueue dead letter for agent %s client %d: %v",
			intent.AgentID, intent.ClientID, err)
	}
}
