package main

import "time"

// ============================================================================
// SURICATA REPORTER - HELPER FUNCTIONS
// ============================================================================
// Extract and convert fields from EVE JSON entries

// extractTimestamp extracts timestamp from EVE entry
func (r *SuricataReporter) extractTimestamp(entry map[string]interface{}) time.Time {
	if ts, ok := entry["timestamp"].(string); ok {
		t, err := time.Parse(time.RFC3339Nano, ts)
		if err == nil {
			return t
		}
	}
	return time.Now()
}

// extractString extracts string field from entry
func (r *SuricataReporter) extractString(entry map[string]interface{}, key string) string {
	if val, ok := entry[key].(string); ok {
		return val
	}
	return ""
}

// extractNestedString extracts nested string field
func (r *SuricataReporter) extractNestedString(entry map[string]interface{}, keys []string) string {
	current := entry
	for i, key := range keys {
		if i == len(keys)-1 {
			// Last key - extract string
			if val, ok := current[key].(string); ok {
				return val
			}
			return ""
		}
		// Intermediate key - navigate down
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return ""
		}
	}
	return ""
}

// extractInt extracts int field from entry
func (r *SuricataReporter) extractInt(entry map[string]interface{}, key string) int {
	if val, ok := entry[key].(float64); ok {
		return int(val)
	}
	return 0
}

// extractInt64 extracts int64 field from entry
func (r *SuricataReporter) extractInt64(entry map[string]interface{}, key string) int64 {
	if val, ok := entry[key].(float64); ok {
		return int64(val)
	}
	return 0
}

// extractSeverity extracts severity from alert object
func (r *SuricataReporter) extractSeverity(entry map[string]interface{}) string {
	if alertObj, ok := entry["alert"].(map[string]interface{}); ok {
		return r.extractSeverityFromInt(alertObj)
	}
	return "unknown"
}

// extractSeverityFromInt converts Suricata severity int to string
func (r *SuricataReporter) extractSeverityFromInt(alertObj map[string]interface{}) string {
	severity, ok := alertObj["severity"].(float64)
	if !ok {
		return "medium"
	}

	// Suricata severity: 1=critical, 2=high, 3=medium, 4=low
	switch int(severity) {
	case 1:
		return "critical"
	case 2:
		return "high"
	case 3:
		return "medium"
	case 4:
		return "low"
	default:
		return "medium"
	}
}
