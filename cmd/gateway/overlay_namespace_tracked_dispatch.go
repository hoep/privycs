package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// TRACKED OVERLAY NAMESPACE LIFECYCLE (delete / rename)
// ============================================================================
//
// The overlay per-peer namespace delete and rename are the last two two-phase
// peer operations that were still fire-and-forget.
//
// WHAT THE GAP ACTUALLY WAS -- it is NOT the synchronous send failure. Both
// dispatch sites already handle that: a failed SendMessage reverts the
// pending_deletion / pending_rename flag and 500s, which is honest. The hole is
// SEND-SUCCEEDS-BUT-ACK-LOST: the agent crashes after receiving the frame, or
// the socket dies before the reply. The peer then sits pending_deletion (or
// pending_rename) FOREVER -- no reconciler re-issues either command (routing-
// state reconcilers key off DB rows and never auto-delete), and the operator
// sees a peer stuck half-way through an operation with no outcome to look at.
//
// Tracking closes it: the attempt owns a `commands` row before it leaves the
// gateway, the acknowledgment/execution deadlines turn a lost ack into a real
// timed_out verdict, and for the delete the DLQ can replay it behind
// OverlayNamespaceDeleteIntentHolds.
//
// The two are classified DIFFERENTLY on purpose, and the difference is the agent
// handler's tolerance of an already-applied state:
//
//   - delete is RETRYABLE: executeOverlayDelete tolerates an already-gone
//     namespace / conf / interface, so a replay after a partial delete converges.
//   - rename is BLACKLISTED: renameOverlayNamespace requires old_peer_name to
//     still exist. A replay of a rename that LANDED but whose ack was lost fails
//     looking for a name that is gone -- reporting a hard failure for work that
//     succeeded. See dlqNeverRetryCommandTypes.

// dispatchTrackedOverlayNamespaceDelete dispatches the overlay namespace teardown
// for a peer on the TRACKED path.
//
// The payload carries exactly the keys the agent's deleteOverlayNamespace reads
// (OverlayDeletePayload: peer_id, peer_name, namespace -- the last as the legacy
// fallback it derives peer_name from when peer_name is absent) AND the key the
// DLQ fence reads (peer_id). peer_id is additionally stamped into Metadata so the
// completion hook can finalize without re-parsing the payload.
func (g *Gateway) dispatchTrackedOverlayNamespaceDelete(
	ctx context.Context,
	agentID string,
	peerID int,
	peerName, namespaceName, interfaceName string,
	userID, userEmail string,
) (*Command, error) {
	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeOverlayNamespaceDelete,
		Payload: CommandPayload{
			"peer_id":   peerID,
			"peer_name": peerName,
			"namespace": namespaceName,
		},
		AgentID:  agentID,
		UserID:   userID,
		Username: userEmail,
	})
	// cmd is non-nil whenever the command was persisted (including the
	// offline-agent error path); it is nil only on a persistence failure.
	if cmd != nil {
		cmd.Metadata["peer_id"] = peerID
		cmd.Metadata["interface_name"] = interfaceName
	}
	return cmd, err
}

// dispatchTrackedOverlayNamespaceRename dispatches the overlay namespace rename
// for a peer on the TRACKED path.
//
// The payload carries exactly the keys the agent's renameOverlayNamespace reads
// (OverlayRenamePayload: peer_id, old_peer_name, new_peer_name). The names are
// ALSO stamped into Metadata because the completion hook needs them to write the
// new peer_name -- the legacy path carried them in PeerCommandContext.ExtraData,
// which a tracked command does not have.
func (g *Gateway) dispatchTrackedOverlayNamespaceRename(
	ctx context.Context,
	agentID string,
	peerID int,
	oldPeerName, newPeerName string,
	userID, userEmail string,
) (*Command, error) {
	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeOverlayNamespaceRename,
		Payload: CommandPayload{
			"peer_id":       peerID,
			"old_peer_name": oldPeerName,
			"new_peer_name": newPeerName,
		},
		AgentID:  agentID,
		UserID:   userID,
		Username: userEmail,
	})
	if cmd != nil {
		cmd.Metadata["peer_id"] = peerID
		cmd.Metadata["old_peer_name"] = oldPeerName
		cmd.Metadata["new_peer_name"] = newPeerName
	}
	return cmd, err
}

// finalizeTrackedOverlayNamespace is the CommandTracker completion hook for the
// tracked overlay namespace delete and rename. It re-homes PHASE 2 of both
// two-phase commits off handlePeerCommandResponse (which is requestID-keyed and
// therefore never fires for a tracked command) and onto the command-completion
// path.
//
// It reproduces the legacy responder's "delete_overlay" and "rename_overlay"
// branches -- success finalizers AND failure rollbacks -- verbatim, including
// their audit lines. A timeout reaches neither (see CompleteCommand): for the
// delete that is exactly right, because leaving the row pending_deletion is what
// lets the fenced DLQ retry replay it; for the rename it leaves the peer
// pending_rename, which is the same state the legacy path left it in, but now
// with a visible timed_out command behind it instead of silence.
//
// It is a no-op for every other command type.
func (g *Gateway) finalizeTrackedOverlayNamespace(cmd *Command) {
	if cmd == nil {
		return
	}
	switch cmd.CommandType {
	case CommandTypeOverlayNamespaceDelete:
		g.finalizeTrackedOverlayNamespaceDelete(cmd)
	case CommandTypeOverlayNamespaceRename:
		g.finalizeTrackedOverlayNamespaceRename(cmd)
	}
}

// finalizeTrackedOverlayNamespaceDelete completes (or rolls back) PHASE 2 of the
// overlay provider peer deletion, mirroring the legacy "delete_overlay" branch.
func (g *Gateway) finalizeTrackedOverlayNamespaceDelete(cmd *Command) {
	peerID, ok := metadataPeerID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedOverlayNamespaceDelete: tracked %s %s has no peer_id in metadata; cannot finalize",
			cmd.CommandType, cmd.ID)
		return
	}

	db := g.finalizerDB()
	if db == nil {
		logger.Error("finalizeTrackedOverlayNamespaceDelete: database unavailable, cannot finalize peer %d", peerID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	wgRepo := repository.NewWireGuardSQL(db)
	interfaceName, _ := cmd.Metadata["interface_name"].(string)

	if cmd.Success != nil && *cmd.Success {
		// PHASE 2: the agent confirmed the namespace teardown; drop the row.
		// HardDeletePeerIfPending only removes it while it is still
		// pending_deletion, so a peer legitimately restored in the meantime is
		// left untouched.
		if err := wgRepo.HardDeletePeerIfPending(ctx, peerID); err != nil {
			logger.Error("gateway: PHASE 2 FAILED - Cannot delete overlay provider peer %d from database after agent success: %v",
				peerID, err)
			return
		}
		logger.Info("gateway: PHASE 2 COMPLETE - Overlay provider peer %d deleted from database after agent namespace cleanup confirmation",
			peerID)
		logger.Info("gateway: OVERLAY_PEER_DELETED | peer_id=%d, interface=%s, agent=%s, user=%s",
			peerID, interfaceName, cmd.AgentID, cmd.InitiatedByUsername)

		// Preserve the system-activity record the legacy finalizer wrote.
		g.LogPeerDeleted(cmd.InitiatedByUserID, cmd.InitiatedByUsername,
			fmt.Sprintf("%d", peerID), "overlay-provider", interfaceName)
		return
	}

	// ROLLBACK: the agent reported the namespace cleanup FAILED. Restore the peer,
	// exactly as the legacy responder did.
	if err := wgRepo.RevertPeerPendingDeletionActive(ctx, peerID); err != nil {
		logger.Info("[CRITICAL] gateway: Failed to rollback pending_deletion for overlay provider peer %d: %v - MANUAL INTERVENTION REQUIRED",
			peerID, err)
		return
	}
	logger.Info("gateway: Rollback successful - overlay provider peer %d pending_deletion reverted to false, namespace cleanup failed: %s",
		peerID, cmd.ErrorMessage)
}

// finalizeTrackedOverlayNamespaceRename completes (or rolls back) PHASE 2 of the
// overlay peer rename, mirroring the legacy "rename_overlay" branch.
func (g *Gateway) finalizeTrackedOverlayNamespaceRename(cmd *Command) {
	peerID, ok := metadataPeerID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedOverlayNamespaceRename: tracked %s %s has no peer_id in metadata; cannot finalize",
			cmd.CommandType, cmd.ID)
		return
	}

	db := g.finalizerDB()
	if db == nil {
		logger.Error("finalizeTrackedOverlayNamespaceRename: database unavailable, cannot finalize peer %d", peerID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	wgRepo := repository.NewWireGuardSQL(db)
	oldPeerName, _ := cmd.Metadata["old_peer_name"].(string)
	newPeerName, _ := cmd.Metadata["new_peer_name"].(string)

	if cmd.Success != nil && *cmd.Success {
		if newPeerName == "" {
			logger.Error("gateway: PHASE 2 FAILED - Missing new_peer_name in metadata for peer %d", peerID)
			return
		}

		newNamespace := fmt.Sprintf("ns-%s", newPeerName)
		if err := wgRepo.CompleteOverlayPeerRename(ctx, newPeerName, newNamespace, peerID); err != nil {
			logger.Error("gateway: PHASE 2 FAILED - Cannot update peer_name for peer %d from '%s' to '%s': %v",
				peerID, oldPeerName, newPeerName, err)
			return
		}
		logger.Info("gateway: PHASE 2 COMPLETE - Overlay peer %d renamed from '%s' to '%s' after agent confirmation",
			peerID, oldPeerName, newPeerName)
		logger.Info("gateway: OVERLAY_PEER_RENAMED | peer_id=%d, old_name=%s, new_name=%s, agent=%s, user=%s",
			peerID, oldPeerName, newPeerName, cmd.AgentID, cmd.InitiatedByUsername)
		return
	}

	// ROLLBACK: the agent reported the rename FAILED. Clear pending_rename,
	// exactly as the legacy responder did.
	if err := wgRepo.RevertPeerPendingRename(ctx, peerID); err != nil {
		logger.Info("[CRITICAL] gateway: Failed to rollback pending_rename for overlay provider peer %d: %v - MANUAL INTERVENTION REQUIRED",
			peerID, err)
		return
	}
	logger.Info("gateway: Rollback successful - overlay peer %d pending_rename reverted to false, rename from '%s' to '%s' failed: %s",
		peerID, oldPeerName, newPeerName, cmd.ErrorMessage)
}
