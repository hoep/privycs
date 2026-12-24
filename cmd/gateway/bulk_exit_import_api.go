package main

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// maxBulkZipBytes caps the uploaded archive size (64 MiB). Profile bundles are
// small text files; this is generous while bounding memory use.
const maxBulkZipBytes = 64 << 20

// bulkExtProtocol maps a profile file extension to its VPN protocol. This is the
// single source of truth for protocol detection from a ZIP.
var bulkExtProtocol = map[string]string{
	".conf": "wireguard",
	".ovpn": "openvpn",
}

var (
	bulkNameInvalid  = regexp.MustCompile(`[^A-Z0-9_-]+`)
	bulkNameCollapse = regexp.MustCompile(`_{2,}`)
)

// isBulkConfigEntry filters ZIP entries down to candidate profile files,
// dropping directories, macOS resource forks (__MACOSX) and dotfiles.
func isBulkConfigEntry(name string) bool {
	if name == "" || strings.HasSuffix(name, "/") {
		return false
	}
	if strings.HasPrefix(name, "__MACOSX/") || strings.Contains(name, "/__MACOSX/") {
		return false
	}
	base := path.Base(name)
	if base == "" || strings.HasPrefix(base, ".") {
		return false
	}
	return true
}

// detectBulkProtocol inspects ZIP entry names and returns the single protocol
// the archive belongs to plus the recognised config files. It enforces the
// no-mixed-configs rule: exactly one recognised profile type is allowed. An
// archive with no recognised profiles, or with more than one protocol, is an
// error.
func detectBulkProtocol(entries []string) (protocol string, configFiles []string, err error) {
	seen := map[string]bool{}
	for _, name := range entries {
		if !isBulkConfigEntry(name) {
			continue
		}
		ext := strings.ToLower(path.Ext(name))
		p, ok := bulkExtProtocol[ext]
		if !ok {
			continue
		}
		seen[p] = true
		configFiles = append(configFiles, name)
	}
	if len(configFiles) == 0 {
		return "", nil, fmt.Errorf("no recognised VPN profiles in archive (expected .conf or .ovpn)")
	}
	if len(seen) > 1 {
		protos := make([]string, 0, len(seen))
		for p := range seen {
			protos = append(protos, p)
		}
		sort.Strings(protos)
		return "", nil, fmt.Errorf("mixed-protocol archive not allowed (found: %s)", strings.Join(protos, ", "))
	}
	for p := range seen {
		protocol = p
	}
	sort.Strings(configFiles)
	return protocol, configFiles, nil
}

// sanitizeExitName derives an exit-point name from a profile file name: strip
// the directory and extension, upper-case it, keep letters, digits and an
// already-present separator (- or _), and replace any other run with a single _.
func sanitizeExitName(fileName string) string {
	base := path.Base(fileName)
	if ext := path.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	upper := strings.ToUpper(base)
	cleaned := bulkNameInvalid.ReplaceAllString(upper, "_")
	cleaned = bulkNameCollapse.ReplaceAllString(cleaned, "_")
	cleaned = strings.Trim(cleaned, "_-")
	if cleaned == "" {
		return "EXIT"
	}
	return cleaned
}

// listZipEntryNames returns the names of all entries in the archive.
func listZipEntryNames(zipBytes []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(zr.File))
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	return names, nil
}

// lookupProviderInterfaceAgent resolves the owning agent for a provider
// interface in the protocol's interface table. A miss means the interface id
// does not exist for that protocol -- which also validates that the ZIP's
// detected protocol matches the chosen provider interface.
func (g *Gateway) lookupProviderInterfaceAgent(r *http.Request, protocol string, ifaceID int) (string, error) {
	table := map[string]string{
		"wireguard": "wireguard_interfaces",
		"openvpn":   "openvpn_interfaces",
	}[protocol]
	if table == "" {
		return "", fmt.Errorf("unsupported protocol %q", protocol)
	}
	var agentID string
	// #nosec G201 -- table is selected from a fixed whitelist above, never from user input
	// Only provider interfaces: the two tables have separate id sequences, so
	// a bare id could name an unrelated client interface (wg0) of the other
	// protocol, and the import would attach 0.0.0.0/0 peers to it.
	query := fmt.Sprintf("SELECT agent_id FROM %s WHERE id = $1 AND interface_role = 'overlay_providers'", table)
	err := g.dbManager.GetDB().QueryRowContext(r.Context(), query, ifaceID).Scan(&agentID)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("no %s provider interface with id %d", protocol, ifaceID)
	}
	if err != nil {
		return "", err
	}
	return agentID, nil
}

// HandleBulkExitImport (Phase A) accepts a homogeneous ZIP of VPN profiles plus
// a parent provider interface, detects the protocol, enforces the no-mixed-
// configs guard, and records a job with one pending item per profile file.
// The per-file namespace provisioning (Phase B) is performed asynchronously.
func (g *Gateway) HandleBulkExitImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxBulkZipBytes); err != nil {
		respondError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return
	}
	ifaceID, err := strconv.Atoi(strings.TrimSpace(r.FormValue("provider_interface_id")))
	if err != nil || ifaceID <= 0 {
		respondError(w, http.StatusBadRequest, "provider_interface_id is required")
		return
	}
	file, _, err := r.FormFile("zip")
	if err != nil {
		respondError(w, http.StatusBadRequest, "zip file is required (form field 'zip')")
		return
	}
	defer func() { _ = file.Close() }()

	zipBytes, err := io.ReadAll(io.LimitReader(file, maxBulkZipBytes))
	if err != nil {
		respondError(w, http.StatusBadRequest, "failed to read upload: "+err.Error())
		return
	}
	entries, err := listZipEntryNames(zipBytes)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid ZIP archive: "+err.Error())
		return
	}
	protocol, configFiles, err := detectBulkProtocol(entries)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	agentID, err := g.lookupProviderInterfaceAgent(r, protocol, ifaceID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	db := g.dbManager.GetDB()
	var jobID int64
	if err := db.QueryRowContext(r.Context(), `
		INSERT INTO bulk_exit_import_jobs (protocol, provider_interface_id, agent_id, total, status)
		VALUES ($1, $2, $3, $4, 'pending') RETURNING id`,
		protocol, ifaceID, agentID, len(configFiles)).Scan(&jobID); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create import job: "+err.Error())
		return
	}
	for _, fn := range configFiles {
		if _, err := db.ExecContext(r.Context(), `
			INSERT INTO bulk_exit_import_job_items (job_id, file_name, exit_name, status)
			VALUES ($1, $2, $3, 'pending')`, jobID, fn, sanitizeExitName(fn)); err != nil {
			logger.Error("[BulkImport] job %d: failed to insert item %s: %v", jobID, fn, err)
		}
	}
	logger.Info("[BulkImport] job %d created: protocol=%s files=%d provider_interface=%d agent=%s",
		jobID, protocol, len(configFiles), ifaceID, agentID)

	// Phase B: provision the exits one at a time in the background.
	go g.processBulkExitImportJob(jobID, zipBytes)

	writeBulkJSON(w, http.StatusAccepted, map[string]interface{}{
		"job_id":   jobID,
		"protocol": protocol,
		"total":    len(configFiles),
		"status":   "pending",
	})
}

type bulkImportJobItemView struct {
	ID         int64      `json:"id"`
	FileName   string     `json:"file_name"`
	ExitName   string     `json:"exit_name"`
	ExitID     *int       `json:"exit_id"`
	Status     string     `json:"status"`
	Error      string     `json:"error"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type bulkImportJobView struct {
	ID                  int64                   `json:"id"`
	Protocol            string                  `json:"protocol"`
	ProviderInterfaceID int                     `json:"provider_interface_id"`
	AgentID             string                  `json:"agent_id"`
	Total               int                     `json:"total"`
	Succeeded           int                     `json:"succeeded"`
	Failed              int                     `json:"failed"`
	Status              string                  `json:"status"`
	Error               string                  `json:"error"`
	CreatedAt           time.Time               `json:"created_at"`
	UpdatedAt           time.Time               `json:"updated_at"`
	Items               []bulkImportJobItemView `json:"items"`
}

// HandleGetBulkExitImportJob returns the job and its per-file item status so the
// UI can poll progress.
func (g *Gateway) HandleGetBulkExitImportJob(w http.ResponseWriter, r *http.Request) {
	jobID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	db := g.dbManager.GetDB()
	var job bulkImportJobView
	err = db.QueryRowContext(r.Context(), `
		SELECT id, protocol, provider_interface_id, agent_id, total, succeeded, failed,
		       status, COALESCE(error, ''), created_at, updated_at
		FROM bulk_exit_import_jobs WHERE id = $1`, jobID).Scan(
		&job.ID, &job.Protocol, &job.ProviderInterfaceID, &job.AgentID, &job.Total,
		&job.Succeeded, &job.Failed, &job.Status, &job.Error, &job.CreatedAt, &job.UpdatedAt)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "import job not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT id, file_name, COALESCE(exit_name, ''), exit_id, status, COALESCE(error, ''),
		       started_at, finished_at
		FROM bulk_exit_import_job_items WHERE job_id = $1 ORDER BY id`, jobID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var it bulkImportJobItemView
		if err := rows.Scan(&it.ID, &it.FileName, &it.ExitName, &it.ExitID, &it.Status,
			&it.Error, &it.StartedAt, &it.FinishedAt); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		job.Items = append(job.Items, it)
	}
	if err := rows.Err(); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBulkJSON(w, http.StatusOK, job)
}

// RegisterBulkExitImportRoutes wires the bulk exit-import endpoints.
func RegisterBulkExitImportRoutes(router *mux.Router, gateway *Gateway, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)
	router.HandleFunc("/api/v1/overlay/exits/bulk-import",
		authChain(gateway.HandleBulkExitImport)).Methods(http.MethodPost, http.MethodOptions)
	router.HandleFunc("/api/v1/overlay/exits/bulk-import/{id:[0-9]+}",
		authChain(gateway.HandleGetBulkExitImportJob)).Methods(http.MethodGet, http.MethodOptions)
	router.HandleFunc("/api/v1/overlay/exits/bulk-import/{id:[0-9]+}/retry",
		authChain(gateway.HandleRetryBulkExitImport)).Methods(http.MethodPost, http.MethodOptions)
}

func writeBulkJSON(w http.ResponseWriter, status int, obj interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(obj)
}
