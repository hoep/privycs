package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleRetryBulkExitImport re-activates the FAILED items of a bulk import job
// that already have an exit row (i.e. the exit was created but its namespace
// never came up). Items that failed before a row was created (no exit_id)
// cannot be retried without re-uploading the archive and are left untouched.
func (g *Gateway) HandleRetryBulkExitImport(w http.ResponseWriter, r *http.Request) {
	jobID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	var retryable int
	if err := g.dbManager.GetDB().QueryRowContext(r.Context(),
		`SELECT count(*) FROM bulk_exit_import_job_items
		 WHERE job_id=$1 AND status='failed' AND exit_id IS NOT NULL`, jobID).Scan(&retryable); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if retryable == 0 {
		respondError(w, http.StatusBadRequest,
			"no retryable items (only activation failures with an existing exit can be retried)")
		return
	}

	go g.processBulkRetry(jobID)

	writeBulkJSON(w, http.StatusAccepted, map[string]interface{}{
		"job_id":   jobID,
		"retrying": retryable,
		"status":   "running",
	})
}

// processBulkRetry re-activates each retryable failed item one at a time
// (race-free, like the initial import), then recomputes the job counters.
func (g *Gateway) processBulkRetry(jobID int64) {
	db := g.dbManager.GetDB()
	ctx := context.Background()

	var job bulkJobMeta
	job.ID = jobID
	if err := db.QueryRow(
		`SELECT protocol, provider_interface_id, agent_id FROM bulk_exit_import_jobs WHERE id=$1`,
		jobID).Scan(&job.Protocol, &job.ProviderInterfaceID, &job.AgentID); err != nil {
		logger.Error("[BulkImport] retry job %d: cannot load job: %v", jobID, err)
		return
	}
	_, _ = db.Exec(`UPDATE bulk_exit_import_jobs SET status='running', updated_at=now() WHERE id=$1`, jobID)

	type retryItem struct {
		id     int64
		exitID int
	}
	var items []retryItem
	rows, err := db.Query(
		`SELECT id, exit_id FROM bulk_exit_import_job_items
		 WHERE job_id=$1 AND status='failed' AND exit_id IS NOT NULL ORDER BY id`, jobID)
	if err != nil {
		logger.Error("[BulkImport] retry job %d: load items: %v", jobID, err)
		g.finishBulkJob(jobID, "done", "")
		return
	}
	for rows.Next() {
		var it retryItem
		if err := rows.Scan(&it.id, &it.exitID); err != nil {
			continue
		}
		items = append(items, it)
	}
	_ = rows.Close()

	for _, it := range items {
		_, _ = db.Exec(`UPDATE bulk_exit_import_job_items SET status='running', started_at=now() WHERE id=$1`, it.id)
		if err := g.bulkReactivate(ctx, job, it.exitID); err != nil {
			g.setBulkItemFailed(it.id, it.exitID, err.Error())
			logger.Warning("[BulkImport] retry job %d: exit %d still failing: %v", jobID, it.exitID, err)
		} else {
			g.setBulkItemDone(it.id, it.exitID)
		}
	}

	g.recomputeBulkJobCounters(jobID)
	g.finishBulkJob(jobID, "done", "")
	logger.Info("[BulkImport] retry job %d finished (%d items reattempted)", jobID, len(items))
}

// recomputeBulkJobCounters re-derives succeeded/failed from the item rows.
func (g *Gateway) recomputeBulkJobCounters(jobID int64) {
	_, _ = g.dbManager.GetDB().Exec(`
		UPDATE bulk_exit_import_jobs j SET
			succeeded = (SELECT count(*) FROM bulk_exit_import_job_items WHERE job_id=$1 AND status='done'),
			failed    = (SELECT count(*) FROM bulk_exit_import_job_items WHERE job_id=$1 AND status='failed'),
			updated_at = now()
		WHERE j.id=$1`, jobID)
}

// bulkReactivate re-runs the protocol-specific activation for an existing exit
// row, without re-parsing the original profile (the row already holds
// everything activation needs).
func (g *Gateway) bulkReactivate(ctx context.Context, job bulkJobMeta, exitID int) error {
	switch job.Protocol {
	case "wireguard":
		nsManager := NewOverlayNamespaceManager(g.dbManager.GetDB, g)
		return nsManager.ActivatePeerNamespace(ctx, exitID, job.ProviderInterfaceID)
	case "openvpn":
		return g.activateOpenVPNOverlayExitByID(ctx, exitID)
	case "ipsec":
		return g.reactivateIPSecExit(ctx, job, exitID)
	default:
		return fmt.Errorf("unsupported protocol %q", job.Protocol)
	}
}

// activateOpenVPNOverlayExitByID reloads the exit + provider and sends the
// ovpn_overlay_activate command (same payload the bulk import builds). Used by
// the bulk-retry path AND by the single-create auto-activation. Self-contained:
// the target agent is derived from the provider, so no job/agentID is needed.
func (g *Gateway) activateOpenVPNOverlayExitByID(ctx context.Context, exitID int) error {
	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		return fmt.Errorf("load exit %d: %w", exitID, err)
	}
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		return fmt.Errorf("load provider %d: %w", exit.ProviderID, err)
	}
	configContent := g.generateOpenVPNOverlayConfig(exit, provider)
	if configContent == "" {
		return fmt.Errorf("failed to generate OpenVPN configuration")
	}
	cmdArgs := map[string]interface{}{
		"exit_id":        exit.ID,
		"exit_name":      exit.ExitName,
		"provider_id":    exit.ProviderID,
		"config_content": configContent,
		"autostart":      exit.Autostart,
		"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
		"use_dco":        provider.UseDCO,
	}
	if authContent := g.buildBulkOpenVPNAuthContent(exit, provider); authContent != "" {
		cmdArgs["auth_content"] = authContent
	}
	if _, err := g.SendCommandAndWait(provider.AgentID, "ovpn_overlay_activate", cmdArgs, bulkActivateTimeout); err != nil {
		return err
	}
	_ = exitRepo.SetActive(ctx, exit.ID, true)
	return nil
}

// reactivateIPSecExit reloads the exit's connection fields and re-sends the
// ipsec_overlay_activate command.
func (g *Gateway) reactivateIPSecExit(ctx context.Context, job bulkJobMeta, exitID int) error {
	db := g.dbManager.GetDB()
	var exitName, serverHostname, remoteID string
	var serverPort, providerID int
	if err := db.QueryRowContext(ctx, `
		SELECT exit_name, server_hostname, server_port, provider_id, COALESCE(remote_id,'')
		FROM ipsec_overlay_exits WHERE id=$1`, exitID).Scan(
		&exitName, &serverHostname, &serverPort, &providerID, &remoteID); err != nil {
		return fmt.Errorf("load ipsec exit %d: %w", exitID, err)
	}
	args := map[string]interface{}{
		"exit_name":       exitName,
		"exit_id":         exitID,
		"provider_id":     providerID,
		"server_hostname": serverHostname,
		"server_port":     serverPort,
		"remote_id":       remoteID,
	}
	if _, err := g.SendCommandAndWait(job.AgentID, "ipsec_overlay_activate", args, bulkActivateTimeout); err != nil {
		return err
	}
	return nil
}
