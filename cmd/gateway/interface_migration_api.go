package main

import (
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"

	"github.com/gorilla/mux"
)

// HandleMigrationPreview returns a preview of what will be migrated
func (g *Gateway) HandleMigrationPreview(w http.ResponseWriter, r *http.Request) {
	var req MigrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	preview, err := g.migrationService.Preview(r.Context(), req)
	if err != nil {
		logger.Info("[MigrationAPI] Preview failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"preview": preview,
	})
}

// HandleMigrationExecute starts a migration job
func (g *Gateway) HandleMigrationExecute(w http.ResponseWriter, r *http.Request) {
	var req MigrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get user from context
	userID := ""
	claims, ok := GetUserClaims(r)
	if ok {
		userID = claims.UserID
	}

	job, err := g.migrationService.Execute(r.Context(), req, userID)
	if err != nil {
		logger.Info("[MigrationAPI] Execute failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	logger.Info("[MigrationAPI] Migration started: job=%s, %s %s from %s to %s",
		job.ID, req.Mode, req.Protocol, req.SourceAgentID, req.TargetAgentID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"job":     job,
	})
}

// HandleMigrationJobs returns all migration jobs
func (g *Gateway) HandleMigrationJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := g.migrationService.ListJobs(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list jobs", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"jobs":    jobs,
	})
}

// HandleMigrationJobStatus returns the status of a single migration job
func (g *Gateway) HandleMigrationJobStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	job, err := g.migrationService.GetJob(r.Context(), jobID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Job not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"job":     job,
	})
}

// HandleMigrationRollback rolls back a failed migration
func (g *Gateway) HandleMigrationRollback(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	if err := g.migrationService.Rollback(r.Context(), jobID); err != nil {
		logger.Info("[MigrationAPI] Rollback failed for job %s: %v", jobID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Migration rolled back successfully",
	})
}

// HandleMigrationRedeploy re-deploys an interface to its target agent.
// Used when a clone job completed in the DB but the physical deployment failed.
func (g *Gateway) HandleMigrationRedeploy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	db := g.connectionPool.GetDB()

	var sourceAgentID, targetAgentID, protocol string
	var targetInterfaceID int
	err := db.QueryRowContext(r.Context(), `
		SELECT source_agent_id, target_agent_id, protocol, target_interface_id
		FROM interface_migration_jobs WHERE id = $1 AND status = 'completed'
	`, jobID).Scan(&sourceAgentID, &targetAgentID, &protocol, &targetInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "completed migration job not found", nil)
		return
	}

	var deployErr error
	switch protocol {
	case "wireguard":
		deployErr = g.migrationService.DeployWireguardToAgent(r.Context(), db, sourceAgentID, targetAgentID, targetInterfaceID)
	case "openvpn":
		deployErr = g.migrationService.DeployOpenVPNToAgent(r.Context(), db, targetAgentID, targetInterfaceID)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol: "+protocol, nil)
		return
	}

	if deployErr != nil {
		logger.Info("[MigrationAPI] Redeploy failed for job %s: %v", jobID, deployErr)
		respondWithError(w, http.StatusInternalServerError, "redeploy failed: "+deployErr.Error(), nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Interface redeployed to agent successfully",
	})
}

// HandleMigrationCancel cancels a pending migration job
func (g *Gateway) HandleMigrationCancel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	db := g.connectionPool.GetDB()
	result, err := db.ExecContext(r.Context(), `DELETE FROM interface_migration_jobs WHERE id = $1 AND status = 'pending'`, jobID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to cancel job", nil)
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		respondWithError(w, http.StatusNotFound, "Job not found or not in pending state", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Migration job cancelled",
	})
}
