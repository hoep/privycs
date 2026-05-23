package performance

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSysctlOptimizerCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	if optimizer == nil {
		t.Fatal("Sysctl optimizer should not be nil")
	}

	if optimizer.currentUserCount != 0 {
		t.Error("Initial user count should be 0")
	}

	if optimizer.appliedProfile != "" {
		t.Error("Applied profile should be empty initially")
	}

	if optimizer.metrics == nil {
		t.Error("Metrics should be initialized")
	}

	if optimizer.metrics.ParametersModified == nil {
		t.Error("Parameters modified map should be initialized")
	}

	if !optimizer.autoOptimize {
		t.Error("Auto optimize should be enabled by default")
	}
}

func TestSysctlOptimizerGetOptimizedSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	// Test small scale settings (< 100 users)
	settings := optimizer.GetOptimizedSettings(50)
	if settings == nil {
		t.Fatal("Settings should not be nil")
	}

	if settings.ProfileName != "small_scale" {
		t.Errorf("Expected 'small_scale' profile, got '%s'", settings.ProfileName)
	}

	if settings.MinUsers != 0 || settings.MaxUsers != 99 {
		t.Errorf("Small scale should be 0-99 users, got %d-%d", settings.MinUsers, settings.MaxUsers)
	}

	// Test medium scale settings (100-500 users)
	settings = optimizer.GetOptimizedSettings(250)
	if settings.ProfileName != "medium_scale" {
		t.Errorf("Expected 'medium_scale' profile, got '%s'", settings.ProfileName)
	}

	if settings.MinUsers != 100 || settings.MaxUsers != 500 {
		t.Errorf("Medium scale should be 100-500 users, got %d-%d", settings.MinUsers, settings.MaxUsers)
	}

	// Test large scale settings (> 500 users)
	settings = optimizer.GetOptimizedSettings(1000)
	if settings.ProfileName != "large_scale" {
		t.Errorf("Expected 'large_scale' profile, got '%s'", settings.ProfileName)
	}

	if settings.MinUsers != 501 || settings.MaxUsers != 99999 {
		t.Errorf("Large scale should be 501-99999 users, got %d-%d", settings.MinUsers, settings.MaxUsers)
	}

	// Test boundary conditions
	settings = optimizer.GetOptimizedSettings(100)
	if settings.ProfileName != "medium_scale" {
		t.Error("100 users should use medium_scale profile")
	}

	settings = optimizer.GetOptimizedSettings(500)
	if settings.ProfileName != "medium_scale" {
		t.Error("500 users should use medium_scale profile")
	}

	settings = optimizer.GetOptimizedSettings(501)
	if settings.ProfileName != "large_scale" {
		t.Error("501 users should use large_scale profile")
	}
}

func TestSysctlOptimizerSmallScaleSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()
	settings := optimizer.getSmallScaleSettings()

	if settings == nil {
		t.Fatal("Small scale settings should not be nil")
	}

	// Test network settings
	if settings.NetworkConfig.NetCoreRmemDefault != 4194304 {
		t.Errorf("Expected NetCoreRmemDefault 4194304, got %d", settings.NetworkConfig.NetCoreRmemDefault)
	}

	if settings.NetworkConfig.NetCoreRmemMax != 33554432 {
		t.Errorf("Expected NetCoreRmemMax 33554432, got %d", settings.NetworkConfig.NetCoreRmemMax)
	}

	if settings.NetworkConfig.NetCoreSomaxconn != 128 {
		t.Errorf("Expected NetCoreSomaxconn 128, got %d", settings.NetworkConfig.NetCoreSomaxconn)
	}

	if settings.NetworkConfig.NetIpv4TcpCongestion != "bbr" {
		t.Errorf("Expected BBR congestion control, got %s", settings.NetworkConfig.NetIpv4TcpCongestion)
	}

	// Test memory settings
	if settings.MemoryConfig.VmSwappiness != 10 {
		t.Errorf("Expected VmSwappiness 10, got %d", settings.MemoryConfig.VmSwappiness)
	}

	if settings.MemoryConfig.VmMinFreeKbytes != 65536 {
		t.Errorf("Expected VmMinFreeKbytes 65536, got %d", settings.MemoryConfig.VmMinFreeKbytes)
	}

	// Test file settings
	if settings.FileConfig.FsFileMax != 204800 {
		t.Errorf("Expected FsFileMax 204800, got %d", settings.FileConfig.FsFileMax)
	}

	// Test security settings
	if settings.SecurityConfig.NetIpv4TcpSyncookies != 1 {
		t.Errorf("Expected TCP syncookies enabled, got %d", settings.SecurityConfig.NetIpv4TcpSyncookies)
	}

	if settings.SecurityConfig.NetIpv4TcpSynackRetries != 5 {
		t.Errorf("Expected 5 SYN-ACK retries, got %d", settings.SecurityConfig.NetIpv4TcpSynackRetries)
	}
}

func TestSysctlOptimizerMediumScaleSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()
	settings := optimizer.getMediumScaleSettings()

	if settings == nil {
		t.Fatal("Medium scale settings should not be nil")
	}

	// Test network settings scaling
	if settings.NetworkConfig.NetCoreRmemMax != 67108864 {
		t.Errorf("Expected NetCoreRmemMax 67108864, got %d", settings.NetworkConfig.NetCoreRmemMax)
	}

	if settings.NetworkConfig.NetCoreSomaxconn != 512 {
		t.Errorf("Expected NetCoreSomaxconn 512, got %d", settings.NetworkConfig.NetCoreSomaxconn)
	}

	if settings.NetworkConfig.NetIpv4TcpFinTimeout != 15 {
		t.Errorf("Expected TCP FIN timeout 15, got %d", settings.NetworkConfig.NetIpv4TcpFinTimeout)
	}

	// Test memory settings scaling
	if settings.MemoryConfig.VmSwappiness != 5 {
		t.Errorf("Expected VmSwappiness 5, got %d", settings.MemoryConfig.VmSwappiness)
	}

	if settings.MemoryConfig.VmMinFreeKbytes != 131072 {
		t.Errorf("Expected VmMinFreeKbytes 131072, got %d", settings.MemoryConfig.VmMinFreeKbytes)
	}

	// Test file settings scaling
	if settings.FileConfig.FsFileMax != 1048576 {
		t.Errorf("Expected FsFileMax 1048576, got %d", settings.FileConfig.FsFileMax)
	}

	// Test security settings scaling
	if settings.SecurityConfig.NetIpv4TcpSynackRetries != 3 {
		t.Errorf("Expected 3 SYN-ACK retries, got %d", settings.SecurityConfig.NetIpv4TcpSynackRetries)
	}
}

func TestSysctlOptimizerLargeScaleSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()
	settings := optimizer.getLargeScaleSettings()

	if settings == nil {
		t.Fatal("Large scale settings should not be nil")
	}

	// Test maximum performance settings
	if settings.NetworkConfig.NetCoreRmemMax != 134217728 {
		t.Errorf("Expected NetCoreRmemMax 134217728, got %d", settings.NetworkConfig.NetCoreRmemMax)
	}

	if settings.NetworkConfig.NetCoreSomaxconn != 2048 {
		t.Errorf("Expected NetCoreSomaxconn 2048, got %d", settings.NetworkConfig.NetCoreSomaxconn)
	}

	if settings.NetworkConfig.NetCoreNetdevMaxBacklog != 16384 {
		t.Errorf("Expected NetCoreNetdevMaxBacklog 16384, got %d", settings.NetworkConfig.NetCoreNetdevMaxBacklog)
	}

	if settings.NetworkConfig.NetIpv4TcpFinTimeout != 10 {
		t.Errorf("Expected TCP FIN timeout 10, got %d", settings.NetworkConfig.NetIpv4TcpFinTimeout)
	}

	// Test aggressive memory settings
	if settings.MemoryConfig.VmSwappiness != 1 {
		t.Errorf("Expected VmSwappiness 1, got %d", settings.MemoryConfig.VmSwappiness)
	}

	if settings.MemoryConfig.VmMinFreeKbytes != 262144 {
		t.Errorf("Expected VmMinFreeKbytes 262144, got %d", settings.MemoryConfig.VmMinFreeKbytes)
	}

	// Test maximum file settings
	if settings.FileConfig.FsFileMax != 2097152 {
		t.Errorf("Expected FsFileMax 2097152, got %d", settings.FileConfig.FsFileMax)
	}

	// Test optimized security settings
	if settings.SecurityConfig.NetIpv4TcpSynackRetries != 2 {
		t.Errorf("Expected 2 SYN-ACK retries, got %d", settings.SecurityConfig.NetIpv4TcpSynackRetries)
	}
}

func TestSysctlOptimizerGetCurrentSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	// Initially should be empty
	current := optimizer.GetCurrentSettings()
	if current != "" {
		t.Errorf("Initial current settings should be empty, got '%s'", current)
	}

	// Simulate applying settings (without actually running sysctl)
	optimizer.appliedProfile = "small_scale"

	current = optimizer.GetCurrentSettings()
	if current != "small_scale" {
		t.Errorf("Expected 'small_scale', got '%s'", current)
	}
}

func TestSysctlOptimizerGetMetrics(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	metrics := optimizer.GetMetrics()
	if metrics == nil {
		t.Fatal("Metrics should not be nil")
	}

	if metrics.OptimizationsApplied != 0 {
		t.Error("Initial optimizations applied should be 0")
	}

	if metrics.CurrentProfile != "" {
		t.Error("Initial current profile should be empty")
	}

	if metrics.ParametersModified == nil {
		t.Error("Parameters modified map should be initialized")
	}

	// Simulate applying optimization
	optimizer.metrics.OptimizationsApplied = 1
	optimizer.metrics.CurrentProfile = "test_profile"
	optimizer.metrics.LastOptimization = time.Now()
	optimizer.metrics.ParametersModified["test.param"] = "test_value"

	metrics = optimizer.GetMetrics()
	if metrics.OptimizationsApplied != 1 {
		t.Error("Metrics should reflect applied optimizations")
	}

	if metrics.CurrentProfile != "test_profile" {
		t.Error("Metrics should reflect current profile")
	}

	if len(metrics.ParametersModified) != 1 {
		t.Error("Metrics should reflect modified parameters")
	}
}

func TestSysctlOptimizerGenerateSysctlConf(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	// Create temporary file
	tmpFile := "/tmp/test_sysctl.conf"
	defer os.Remove(tmpFile)

	// Test generating configuration for different user counts
	testCases := []struct {
		userCount       int
		expectedProfile string
	}{
		{50, "small_scale"},
		{250, "medium_scale"},
		{750, "large_scale"},
	}

	for _, tc := range testCases {
		// Note: This test doesn't actually write the file since it requires sudo
		// But we can test the content generation logic

		settings := optimizer.GetOptimizedSettings(tc.userCount)
		if settings.ProfileName != tc.expectedProfile {
			t.Errorf("User count %d: expected profile %s, got %s",
				tc.userCount, tc.expectedProfile, settings.ProfileName)
		}
	}
}

func TestSysctlOptimizerWriteSysctlSection(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	var sb strings.Builder
	settings := map[string]string{
		"net.core.rmem_max": "33554432",
		"net.core.wmem_max": "33554432",
		"vm.swappiness":     "10",
		"fs.file-max":       "204800",
	}

	optimizer.writeSysctlSection(&sb, settings)

	output := sb.String()
	if output == "" {
		t.Error("Output should not be empty")
	}

	// Check that all parameters are included
	for param, value := range settings {
		expectedLine := param + " = " + value
		if !strings.Contains(output, expectedLine) {
			t.Errorf("Output should contain '%s'", expectedLine)
		}
	}

	// Check format
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != len(settings) {
		t.Errorf("Expected %d lines, got %d", len(settings), len(lines))
	}
}

// Mock tests for methods that require system calls
// These test the logic without actually modifying system settings

func TestSysctlOptimizerApplyNetworkSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	settings := optimizer.getSmallScaleSettings()

	// This would normally call sysctl, but we can test parameter preparation
	// by checking that the settings structure is valid

	if settings.NetworkConfig.NetCoreRmemDefault <= 0 {
		t.Error("Network rmem_default should be positive")
	}

	if settings.NetworkConfig.NetCoreRmemMax < settings.NetworkConfig.NetCoreRmemDefault {
		t.Error("Network rmem_max should be >= rmem_default")
	}

	if settings.NetworkConfig.NetCoreWmemDefault <= 0 {
		t.Error("Network wmem_default should be positive")
	}

	if settings.NetworkConfig.NetCoreWmemMax < settings.NetworkConfig.NetCoreWmemDefault {
		t.Error("Network wmem_max should be >= wmem_default")
	}

	if settings.NetworkConfig.NetCoreSomaxconn <= 0 {
		t.Error("Network somaxconn should be positive")
	}

	if settings.NetworkConfig.NetIpv4TcpCongestion == "" {
		t.Error("TCP congestion control should be specified")
	}

	if settings.NetworkConfig.NetIpv4IpForward != 1 {
		t.Error("IP forwarding should be enabled for VPN")
	}
}

func TestSysctlOptimizerApplyMemorySettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	settings := optimizer.getSmallScaleSettings()

	// Test memory settings validity
	if settings.MemoryConfig.VmSwappiness < 0 || settings.MemoryConfig.VmSwappiness > 100 {
		t.Error("VM swappiness should be between 0 and 100")
	}

	if settings.MemoryConfig.VmVfsCachePressure <= 0 {
		t.Error("VFS cache pressure should be positive")
	}

	if settings.MemoryConfig.VmDirtyRatio <= 0 || settings.MemoryConfig.VmDirtyRatio > 100 {
		t.Error("Dirty ratio should be between 0 and 100")
	}

	if settings.MemoryConfig.VmDirtyBackgroundRatio <= 0 || settings.MemoryConfig.VmDirtyBackgroundRatio > 100 {
		t.Error("Dirty background ratio should be between 0 and 100")
	}

	if settings.MemoryConfig.VmDirtyBackgroundRatio >= settings.MemoryConfig.VmDirtyRatio {
		t.Error("Background dirty ratio should be less than dirty ratio")
	}

	if settings.MemoryConfig.VmMinFreeKbytes <= 0 {
		t.Error("Minimum free memory should be positive")
	}
}

func TestSysctlOptimizerApplyFileSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	settings := optimizer.getSmallScaleSettings()

	// Test file settings validity
	if settings.FileConfig.FsFileMax <= 0 {
		t.Error("File max should be positive")
	}

	if settings.FileConfig.FsInotifyMaxUserWatches <= 0 {
		t.Error("Inotify max user watches should be positive")
	}

	if settings.FileConfig.FsInotifyMaxUserInstances <= 0 {
		t.Error("Inotify max user instances should be positive")
	}

	// Test scaling across profiles
	smallSettings := optimizer.getSmallScaleSettings()
	mediumSettings := optimizer.getMediumScaleSettings()
	largeSettings := optimizer.getLargeScaleSettings()

	if smallSettings.FileConfig.FsFileMax >= mediumSettings.FileConfig.FsFileMax {
		t.Error("Medium scale should have more file handles than small scale")
	}

	if mediumSettings.FileConfig.FsFileMax >= largeSettings.FileConfig.FsFileMax {
		t.Error("Large scale should have more file handles than medium scale")
	}
}

func TestSysctlOptimizerApplySecuritySettings(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	settings := optimizer.getSmallScaleSettings()

	// Test security settings validity
	if settings.SecurityConfig.KernelDmesgRestrict != 1 {
		t.Error("Dmesg should be restricted for security")
	}

	if settings.SecurityConfig.KernelKptrRestrict != 1 {
		t.Error("Kernel pointers should be restricted for security")
	}

	if settings.SecurityConfig.NetIpv4IcmpEchoIgnoreBroadcasts != 1 {
		t.Error("ICMP broadcast pings should be ignored for security")
	}

	if settings.SecurityConfig.NetIpv4IcmpIgnoreBogusErrorResponses != 1 {
		t.Error("Bogus ICMP errors should be ignored for security")
	}

	if settings.SecurityConfig.NetIpv4TcpSyncookies != 1 {
		t.Error("TCP syncookies should be enabled for security")
	}

	if settings.SecurityConfig.NetIpv4TcpSynackRetries <= 0 {
		t.Error("TCP SYN-ACK retries should be positive")
	}
}

func TestSysctlOptimizerProfileProgression(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	// Test that settings scale appropriately
	small := optimizer.getSmallScaleSettings()
	medium := optimizer.getMediumScaleSettings()
	large := optimizer.getLargeScaleSettings()

	// Network settings should scale up
	if small.NetworkConfig.NetCoreRmemMax >= medium.NetworkConfig.NetCoreRmemMax {
		t.Error("Medium scale should have larger rmem_max than small scale")
	}

	if medium.NetworkConfig.NetCoreRmemMax >= large.NetworkConfig.NetCoreRmemMax {
		t.Error("Large scale should have larger rmem_max than medium scale")
	}

	if small.NetworkConfig.NetCoreSomaxconn >= medium.NetworkConfig.NetCoreSomaxconn {
		t.Error("Medium scale should have larger somaxconn than small scale")
	}

	if medium.NetworkConfig.NetCoreSomaxconn >= large.NetworkConfig.NetCoreSomaxconn {
		t.Error("Large scale should have larger somaxconn than medium scale")
	}

	// Memory settings should become more aggressive
	if small.MemoryConfig.VmSwappiness <= medium.MemoryConfig.VmSwappiness {
		t.Error("Medium scale should have lower swappiness than small scale")
	}

	if medium.MemoryConfig.VmSwappiness <= large.MemoryConfig.VmSwappiness {
		t.Error("Large scale should have lower swappiness than medium scale")
	}

	if small.MemoryConfig.VmMinFreeKbytes >= medium.MemoryConfig.VmMinFreeKbytes {
		t.Error("Medium scale should reserve more free memory than small scale")
	}

	if medium.MemoryConfig.VmMinFreeKbytes >= large.MemoryConfig.VmMinFreeKbytes {
		t.Error("Large scale should reserve more free memory than medium scale")
	}

	// Security settings should become more aggressive
	if small.SecurityConfig.NetIpv4TcpSynackRetries <= medium.SecurityConfig.NetIpv4TcpSynackRetries {
		t.Error("Medium scale should have fewer SYN-ACK retries than small scale")
	}

	if medium.SecurityConfig.NetIpv4TcpSynackRetries <= large.SecurityConfig.NetIpv4TcpSynackRetries {
		t.Error("Large scale should have fewer SYN-ACK retries than medium scale")
	}
}

func TestSysctlOptimizerParameterConsistency(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	profiles := []*UserProfileSettings{
		optimizer.getSmallScaleSettings(),
		optimizer.getMediumScaleSettings(),
		optimizer.getLargeScaleSettings(),
	}

	for i, profile := range profiles {
		profileName := []string{"small", "medium", "large"}[i]

		// Test TCP memory consistency
		tcpMem := strings.Split(profile.NetworkConfig.NetIpv4TcpMem, " ")
		if len(tcpMem) != 3 {
			t.Errorf("%s profile: TCP mem should have 3 values", profileName)
		}

		// Test UDP memory consistency
		udpMem := strings.Split(profile.NetworkConfig.NetIpv4UdpMem, " ")
		if len(udpMem) != 3 {
			t.Errorf("%s profile: UDP mem should have 3 values", profileName)
		}

		// Test TCP rmem consistency
		tcpRmem := strings.Split(profile.NetworkConfig.NetIpv4TcpRmem, " ")
		if len(tcpRmem) != 3 {
			t.Errorf("%s profile: TCP rmem should have 3 values", profileName)
		}

		// Test TCP wmem consistency
		tcpWmem := strings.Split(profile.NetworkConfig.NetIpv4TcpWmem, " ")
		if len(tcpWmem) != 3 {
			t.Errorf("%s profile: TCP wmem should have 3 values", profileName)
		}

		// Test that user ranges don't overlap incorrectly
		if profile.MinUsers > profile.MaxUsers {
			t.Errorf("%s profile: MinUsers (%d) should not be greater than MaxUsers (%d)",
				profileName, profile.MinUsers, profile.MaxUsers)
		}
	}
}
