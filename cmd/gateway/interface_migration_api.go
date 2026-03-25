package main

import (
	"encoding/json"
	"log"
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

	preview, err := g.migrationService.Preview(req)
	if err != nil {
		log.Printf("[MigrationAPI] Preview failed: %v", err)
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

	job, err := g.migrationService.Execute(req, userID)
	if err != nil {
		log.Printf("[MigrationAPI] Execute failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	log.Printf("[MigrationAPI] Migration started: job=%s, %s %s from %s to %s",
		job.ID, req.Mode, req.Protocol, req.SourceAgentID, req.TargetAgentID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"job":     job,
	})
}

// HandleMigrationJobs returns all migration jobs
func (g *Gateway) HandleMigrationJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := g.migrationService.ListJobs()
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

	job, err := g.migrationService.GetJob(jobID)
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

	if err := g.migrationService.Rollback(jobID); err != nil {
		log.Printf("[MigrationAPI] Rollback failed for job %s: %v", jobID, err)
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

// HandleMigrationCancel cancels a pending migration job
func (g *Gateway) HandleMigrationCancel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	db := g.connectionPool.GetDB()
	result, err := db.Exec(`DELETE FROM interface_migration_jobs WHERE id = $1 AND status = 'pending'`, jobID)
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
