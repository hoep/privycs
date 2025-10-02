package performance

// GetCurrentSettings returns the currently applied settings profile
func (so *SysctlOptimizer) GetCurrentSettings() string {
	return so.appliedProfile
}

// GetMetrics returns optimization metrics
func (so *SysctlOptimizer) GetMetrics() *SysctlMetrics {
	return so.metrics
}
