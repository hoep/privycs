package performance

import (
	"time"
)

// NewSysctlOptimizer creates a new sysctl optimizer
func NewSysctlOptimizer() *SysctlOptimizer {
	return &SysctlOptimizer{
		currentUserCount: 0,
		lastOptimization: time.Time{},
		appliedProfile:   "",
		metrics: &SysctlMetrics{
			ParametersModified: make(map[string]string),
		},
		autoOptimize: true,
	}
}
