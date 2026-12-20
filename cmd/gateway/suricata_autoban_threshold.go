package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// thresholdReached applies the page's "Ban IP after reaching alert threshold
// within time window" (threshold_count alerts from one source within
// threshold_window). Both values were stored but never read, so a single
// alert banned. The current alert is already stored when this runs, so it is
// part of the count. Suricata engine events are not counted: they never ban.
//
// A window that does not parse, or a count of 1 or less, bans on the first
// alert as before rather than not at all.
func (s *SuricataAutoBanService) thresholdReached(ctx context.Context, alert *SuricataAlertEvent, config *SuricataConfig) (bool, int, error) {
	if config.ThresholdCount <= 1 {
		return true, 1, nil
	}
	window, err := time.ParseDuration(config.ThresholdWindow)
	if err != nil || window <= 0 {
		logger.Warning("[AUTOBAN] threshold_window %q for agent %s is not a duration; banning on the first alert",
			config.ThresholdWindow, alert.AgentID)
		return true, 1, nil
	}
	ts := alert.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}
	var n int
	err = s.getDB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM suricata_alerts
		WHERE agent_id = $1 AND src_ip = $2::inet
		  AND timestamp > $3 AND timestamp <= $4
		  AND NOT (signature_id BETWEEN $5 AND $6)
		  AND upper(btrim(signature)) NOT LIKE 'SURICATA %'`,
		alert.AgentID, alert.SrcIP, ts.Add(-window), ts,
		suricataEngineEventSIDMin, suricataEngineEventSIDMax).Scan(&n)
	if err != nil {
		return false, 0, fmt.Errorf("count alerts from %s: %w", alert.SrcIP, err)
	}
	return n >= config.ThresholdCount, n, nil
}
