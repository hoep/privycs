package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// DNS METRICS OPERATIONS
// =============================================================================

// SaveDNSMetrics saves DNS metrics reported by an Agent
func (r *DNSRepository) SaveDNSMetrics(ctx context.Context, metrics *DNSMetrics) error {
	queryTypesJSON, err := json.Marshal(metrics.QueryTypes)
	if err != nil {
		return fmt.Errorf("failed to marshal query_types: %w", err)
	}

	topDomainsJSON, err := json.Marshal(metrics.TopDomains)
	if err != nil {
		return fmt.Errorf("failed to marshal top_domains: %w", err)
	}

	query := `
		INSERT INTO dns_metrics (
			agent_id, queries_total, queries_per_second,
			cache_size, cache_hits, cache_misses, cache_hit_ratio,
			response_noerror, response_nxdomain, response_servfail, response_refused,
			upstream_requests_total, upstream_errors, upstream_latency_avg_ms, upstream_latency_p95_ms,
			query_types, top_domains,
			coredns_uptime_seconds, coredns_memory_bytes, coredns_goroutines,
			coredns_healthy, upstream_healthy, recorded_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
	`

	_, err = r.db.ExecContext(ctx, query,
		metrics.AgentID, metrics.QueriesTotal, metrics.QueriesPerSecond,
		metrics.CacheSize, metrics.CacheHits, metrics.CacheMisses, metrics.CacheHitRatio,
		metrics.ResponseNoError, metrics.ResponseNXDomain, metrics.ResponseServFail, metrics.ResponseRefused,
		metrics.UpstreamRequestsTotal, metrics.UpstreamErrors, metrics.UpstreamLatencyAvgMs, metrics.UpstreamLatencyP95Ms,
		queryTypesJSON, topDomainsJSON,
		metrics.CoreDNSUptimeSeconds, metrics.CoreDNSMemoryBytes, metrics.CoreDNSGoroutines,
		metrics.CoreDNSHealthy, metrics.UpstreamHealthy, metrics.RecordedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save DNS metrics: %w", err)
	}
	return nil
}

// GetLatestDNSMetrics retrieves the latest DNS metrics for an Agent
func (r *DNSRepository) GetLatestDNSMetrics(ctx context.Context, agentID string) (*DNSMetrics, error) {
	query := `
		SELECT id, agent_id, queries_total, queries_per_second,
			cache_size, cache_hits, cache_misses, cache_hit_ratio,
			response_noerror, response_nxdomain, response_servfail, response_refused,
			upstream_requests_total, upstream_errors, upstream_latency_avg_ms, upstream_latency_p95_ms,
			query_types, top_domains,
			coredns_uptime_seconds, coredns_memory_bytes, coredns_goroutines,
			coredns_healthy, upstream_healthy, recorded_at
		FROM dns_metrics
		WHERE agent_id = $1
		ORDER BY recorded_at DESC
		LIMIT 1
	`
	return r.scanSingleMetrics(ctx, query, agentID)
}

// GetDNSMetricsHistory retrieves DNS metrics history for an Agent within a time range
func (r *DNSRepository) GetDNSMetricsHistory(ctx context.Context, agentID string, since time.Time, limit int) ([]DNSMetrics, error) {
	query := `
		SELECT id, agent_id, queries_total, queries_per_second,
			cache_size, cache_hits, cache_misses, cache_hit_ratio,
			response_noerror, response_nxdomain, response_servfail, response_refused,
			upstream_requests_total, upstream_errors, upstream_latency_avg_ms, upstream_latency_p95_ms,
			query_types, top_domains,
			coredns_uptime_seconds, coredns_memory_bytes, coredns_goroutines,
			coredns_healthy, upstream_healthy, recorded_at
		FROM dns_metrics
		WHERE agent_id = $1 AND recorded_at >= $2
		ORDER BY recorded_at DESC
		LIMIT $3
	`
	return r.scanMetricsList(ctx, query, agentID, since, limit)
}

// GetAllLatestDNSMetrics retrieves the latest DNS metrics for all Agents
func (r *DNSRepository) GetAllLatestDNSMetrics(ctx context.Context) ([]DNSMetrics, error) {
	query := `
		SELECT DISTINCT ON (agent_id)
			id, agent_id, queries_total, queries_per_second,
			cache_size, cache_hits, cache_misses, cache_hit_ratio,
			response_noerror, response_nxdomain, response_servfail, response_refused,
			upstream_requests_total, upstream_errors, upstream_latency_avg_ms, upstream_latency_p95_ms,
			query_types, top_domains,
			coredns_uptime_seconds, coredns_memory_bytes, coredns_goroutines,
			coredns_healthy, upstream_healthy, recorded_at
		FROM dns_metrics
		ORDER BY agent_id, recorded_at DESC
	`
	return r.scanMetricsList(ctx, query)
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func (r *DNSRepository) scanSingleMetrics(ctx context.Context, query string, args ...interface{}) (*DNSMetrics, error) {
	var metrics DNSMetrics
	var queryTypesDB, topDomainsDB []byte

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&metrics.ID, &metrics.AgentID, &metrics.QueriesTotal, &metrics.QueriesPerSecond,
		&metrics.CacheSize, &metrics.CacheHits, &metrics.CacheMisses, &metrics.CacheHitRatio,
		&metrics.ResponseNoError, &metrics.ResponseNXDomain, &metrics.ResponseServFail, &metrics.ResponseRefused,
		&metrics.UpstreamRequestsTotal, &metrics.UpstreamErrors, &metrics.UpstreamLatencyAvgMs, &metrics.UpstreamLatencyP95Ms,
		&queryTypesDB, &topDomainsDB,
		&metrics.CoreDNSUptimeSeconds, &metrics.CoreDNSMemoryBytes, &metrics.CoreDNSGoroutines,
		&metrics.CoreDNSHealthy, &metrics.UpstreamHealthy, &metrics.RecordedAt,
	)
	if err != nil {
		return nil, nil // Not found or error
	}

	return unmarshalMetrics(&metrics, queryTypesDB, topDomainsDB)
}

func (r *DNSRepository) scanMetricsList(ctx context.Context, query string, args ...interface{}) ([]DNSMetrics, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query DNS metrics: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var metricsList []DNSMetrics
	for rows.Next() {
		var metrics DNSMetrics
		var queryTypesDB, topDomainsDB []byte

		err := rows.Scan(
			&metrics.ID, &metrics.AgentID, &metrics.QueriesTotal, &metrics.QueriesPerSecond,
			&metrics.CacheSize, &metrics.CacheHits, &metrics.CacheMisses, &metrics.CacheHitRatio,
			&metrics.ResponseNoError, &metrics.ResponseNXDomain, &metrics.ResponseServFail, &metrics.ResponseRefused,
			&metrics.UpstreamRequestsTotal, &metrics.UpstreamErrors, &metrics.UpstreamLatencyAvgMs, &metrics.UpstreamLatencyP95Ms,
			&queryTypesDB, &topDomainsDB,
			&metrics.CoreDNSUptimeSeconds, &metrics.CoreDNSMemoryBytes, &metrics.CoreDNSGoroutines,
			&metrics.CoreDNSHealthy, &metrics.UpstreamHealthy, &metrics.RecordedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan DNS metrics: %w", err)
		}

		m, err := unmarshalMetrics(&metrics, queryTypesDB, topDomainsDB)
		if err != nil {
			return nil, err
		}
		metricsList = append(metricsList, *m)
	}
	return metricsList, rows.Err()
}

func unmarshalMetrics(metrics *DNSMetrics, queryTypesDB, topDomainsDB []byte) (*DNSMetrics, error) {
	if err := json.Unmarshal(queryTypesDB, &metrics.QueryTypes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query_types: %w", err)
	}
	if err := json.Unmarshal(topDomainsDB, &metrics.TopDomains); err != nil {
		return nil, fmt.Errorf("failed to unmarshal top_domains: %w", err)
	}
	return metrics, nil
}
