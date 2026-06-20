package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// bulkJobMeta is the minimal job context the per-protocol pipelines need.
type bulkJobMeta struct {
	ID                  int64
	Protocol            string
	ProviderInterfaceID int
	AgentID             string
}

// bulkGeoResult holds the geo fields derived from an exit's endpoint IP.
type bulkGeoResult struct {
	CountryCode string
	CountryName string
	City        string
	Latitude    float64
	Longitude   float64
}

// enrichGeoFromHost resolves a host (or IP) to an IP and looks it up in the
// GeoLite2 City database. It never fails hard: if the DB is missing or the host
// cannot be resolved, it returns a zero bulkGeoResult so the exit is still created
// (just without geo), per the "create the exit regardless" rule.
func (g *Gateway) enrichGeoFromHost(host string) bulkGeoResult {
	var res bulkGeoResult
	ip := resolveToIP(host)
	if ip == "" {
		return res
	}
	look, err := g.lookupIP(ip)
	if err != nil {
		logger.Warning("[BulkImport] geo lookup failed for %s (%s): %v", host, ip, err)
		return res
	}
	res.CountryCode = look.CountryCode
	res.CountryName = look.Country
	res.City = look.City
	res.Latitude = look.Latitude
	res.Longitude = look.Longitude
	return res
}

// readZipFile reads the full content of a single archive entry.
func readZipFile(f *zip.File) ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("file not found in archive")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(io.LimitReader(rc, maxBulkZipBytes))
}

// processBulkExitImportJob is the sequential, fault-tolerant worker for a bulk
// import job. It processes one profile at a time -- creating the exit row and
// synchronously provisioning the namespace interface on the agent -- so there
// is no concurrent veth/subnet allocation (race-free by construction). A file
// that fails (parse error, or the interface never comes up) is recorded as
// failed and the loop continues; its exit row, when already created, is kept so
// it can be retried later.
func (g *Gateway) processBulkExitImportJob(jobID int64, zipBytes []byte) {
	db := g.dbManager.GetDB()
	ctx := context.Background()

	var job bulkJobMeta
	job.ID = jobID
	if err := db.QueryRow(
		`SELECT protocol, provider_interface_id, agent_id FROM bulk_exit_import_jobs WHERE id=$1`,
		jobID).Scan(&job.Protocol, &job.ProviderInterfaceID, &job.AgentID); err != nil {
		logger.Error("[BulkImport] job %d: cannot load job: %v", jobID, err)
		g.finishBulkJob(jobID, "error", err.Error())
		return
	}

	if _, err := db.Exec(`UPDATE bulk_exit_import_jobs SET status='running', updated_at=now() WHERE id=$1`, jobID); err != nil {
		logger.Error("[BulkImport] job %d: cannot mark running: %v", jobID, err)
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		g.finishBulkJob(jobID, "error", "invalid archive: "+err.Error())
		return
	}
	fileByName := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		fileByName[f.Name] = f
	}

	type jobItem struct {
		id       int64
		fileName string
		exitName string
	}
	var items []jobItem
	rows, err := db.Query(`SELECT id, file_name, COALESCE(exit_name,'') FROM bulk_exit_import_job_items WHERE job_id=$1 ORDER BY id`, jobID)
	if err != nil {
		g.finishBulkJob(jobID, "error", err.Error())
		return
	}
	for rows.Next() {
		var it jobItem
		if err := rows.Scan(&it.id, &it.fileName, &it.exitName); err != nil {
			logger.Error("[BulkImport] job %d: scan item: %v", jobID, err)
			continue
		}
		items = append(items, it)
	}
	_ = rows.Close()

	succeeded, failed := 0, 0
	for _, it := range items {
		_, _ = db.Exec(`UPDATE bulk_exit_import_job_items SET status='running', started_at=now() WHERE id=$1`, it.id)

		var exitID int
		content, rerr := readZipFile(fileByName[it.fileName])
		if rerr != nil {
			exitID, err = 0, rerr
		} else {
			exitID, err = g.bulkCreateAndActivate(ctx, job, it.exitName, content)
		}

		if err != nil {
			failed++
			g.setBulkItemFailed(it.id, exitID, err.Error())
			logger.Warning("[BulkImport] job %d: item %s failed: %v", jobID, it.fileName, err)
		} else {
			succeeded++
			g.setBulkItemDone(it.id, exitID)
		}
		_, _ = db.Exec(`UPDATE bulk_exit_import_jobs SET succeeded=$1, failed=$2, updated_at=now() WHERE id=$3`, succeeded, failed, jobID)
	}

	g.finishBulkJob(jobID, "done", "")
	logger.Info("[BulkImport] job %d finished: %d succeeded, %d failed (total %d)", jobID, succeeded, failed, len(items))
}

// bulkCreateAndActivate dispatches one profile to the protocol-specific
// pipeline. Each pipeline parses the profile, enriches geo, creates the exit
// row and synchronously activates the namespace. It returns the created exit
// row id (>0 once the row exists, even if activation later failed) and an error
// describing a parse/creation/activation failure.
func (g *Gateway) bulkCreateAndActivate(ctx context.Context, job bulkJobMeta, exitName string, content []byte) (int, error) {
	switch job.Protocol {
	case "wireguard":
		return g.bulkCreateWireGuardExit(ctx, job, exitName, content)
	case "openvpn":
		return g.bulkCreateOpenVPNExit(ctx, job, exitName, content)
	case "ipsec":
		return g.bulkCreateIPSecExit(ctx, job, exitName, content)
	default:
		return 0, fmt.Errorf("unsupported protocol %q", job.Protocol)
	}
}

// uniqueBulkExitName appends a numeric suffix if the base name already exists in
// the given table+column, so two profiles whose file names sanitise to the same
// exit name do not collide.
func (g *Gateway) uniqueBulkExitName(ctx context.Context, table, column, base string) string {
	db := g.dbManager.GetDB()
	candidate := base
	for i := 2; i < 1000; i++ {
		var n int
		// #nosec G201 -- table and column come from a fixed protocol whitelist, never user input
		q := fmt.Sprintf("SELECT count(*) FROM %s WHERE %s = $1", table, column)
		if err := db.QueryRowContext(ctx, q, candidate).Scan(&n); err != nil || n == 0 {
			return candidate
		}
		candidate = fmt.Sprintf("%s_%d", base, i)
	}
	return base
}

func (g *Gateway) setBulkItemDone(itemID int64, exitID int) {
	db := g.dbManager.GetDB()
	var exit interface{}
	if exitID > 0 {
		exit = exitID
	}
	_, _ = db.Exec(`UPDATE bulk_exit_import_job_items SET status='done', exit_id=$1, error=NULL, finished_at=now() WHERE id=$2`, exit, itemID)
}

func (g *Gateway) setBulkItemFailed(itemID int64, exitID int, errMsg string) {
	db := g.dbManager.GetDB()
	var exit interface{}
	if exitID > 0 {
		exit = exitID
	}
	_, _ = db.Exec(`UPDATE bulk_exit_import_job_items SET status='failed', exit_id=$1, error=$2, finished_at=now() WHERE id=$3`, exit, errMsg, itemID)
}

func (g *Gateway) finishBulkJob(jobID int64, status, errMsg string) {
	db := g.dbManager.GetDB()
	var e interface{}
	if errMsg != "" {
		e = errMsg
	}
	_, _ = db.Exec(`UPDATE bulk_exit_import_jobs SET status=$1, error=$2, updated_at=now() WHERE id=$3`, status, e, jobID)
}

// bulkActivateTimeout bounds a single per-interface namespace activation.
const bulkActivateTimeout = 120 * time.Second

// newBulkActivateContext returns a context bounded by bulkActivateTimeout for a
// single interface activation.
func newBulkActivateContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), bulkActivateTimeout)
}
