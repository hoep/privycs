package entities

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test AgentGroup Entity Creation
func TestNewAgentGroup(t *testing.T) {
	tests := []struct {
		name        string
		groupName   string
		groupType   GroupType
		description string
		wantError   bool
		errorMsg    string
	}{
		{
			name:        "Valid static group creation",
			groupName:   "Production VPN Agents",
			groupType:   GroupTypeStatic,
			description: "All production VPN agents",
			wantError:   false,
		},
		{
			name:        "Valid dynamic group creation",
			groupName:   "Linux Agents",
			groupType:   GroupTypeDynamic,
			description: "All agents running Linux",
			wantError:   false,
		},
		{
			name:        "Empty group name",
			groupName:   "",
			groupType:   GroupTypeStatic,
			description: "Test group",
			wantError:   true,
			errorMsg:    "group name cannot be empty",
		},
		{
			name:        "Short group name",
			groupName:   "ab",
			groupType:   GroupTypeStatic,
			description: "Test group",
			wantError:   true,
			errorMsg:    "group name must be between 3 and 100 characters",
		},
		{
			name:        "Long group name",
			groupName:   fmt.Sprintf("%0101s", "a"), // 101 characters
			groupType:   GroupTypeStatic,
			description: "Test group",
			wantError:   true,
			errorMsg:    "group name must be between 3 and 100 characters",
		},
		{
			name:        "Valid temporary group",
			groupName:   "Maintenance Window",
			groupType:   GroupTypeTemporary,
			description: "Agents in maintenance",
			wantError:   false,
		},
		{
			name:        "Valid policy group",
			groupName:   "Security Policy Group",
			groupType:   GroupTypePolicy,
			description: "Agents with security policies",
			wantError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group, err := NewAgentGroup(tt.groupName, tt.groupType, tt.description)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, group)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, group)
				assert.Equal(t, tt.groupName, group.Name)
				assert.Equal(t, tt.groupType, group.Type)
				assert.Equal(t, tt.description, group.Description)
				assert.Equal(t, GroupStatusActive, group.Status)
				assert.NotEmpty(t, group.ID)
				assert.Equal(t, 0, group.MemberCount)
				assert.Empty(t, group.AgentIDs)
				assert.NotZero(t, group.CreatedAt)
				assert.NotZero(t, group.UpdatedAt)

				// Check default configuration
				assert.Equal(t, 60, group.Configuration.HeartbeatInterval)
				assert.Equal(t, 3, group.Configuration.MaxFailedHeartbeats)
				assert.True(t, group.Configuration.AutoRecovery)
				assert.True(t, group.Configuration.MonitoringSettings.Enabled)
				assert.True(t, group.Configuration.MonitoringSettings.MetricsCollection)
				assert.True(t, group.Configuration.MonitoringSettings.LogCollection)
				assert.True(t, group.Configuration.MonitoringSettings.HealthChecks)
				assert.True(t, group.Configuration.MonitoringSettings.AlertsEnabled)
				assert.Equal(t, 30, group.Configuration.MonitoringSettings.RetentionDays)
			}
		})
	}
}

// Test GroupID Generation
func TestGenerateGroupID(t *testing.T) {
	tests := []struct {
		name      string
		groupName string
		expected  string // partial expected pattern
	}{
		{
			name:      "Simple name",
			groupName: "Test Group",
			expected:  "group-test-group-",
		},
		{
			name:      "Name with special characters",
			groupName: "Production VPN Agents",
			expected:  "group-production-vpn-agents-",
		},
		{
			name:      "Single word",
			groupName: "Development",
			expected:  "group-development-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := GenerateGroupID(tt.groupName)
			assert.Contains(t, string(id), tt.expected)
			assert.True(t, len(string(id)) > len(tt.expected))
		})
	}

	t.Run("Generated group IDs are unique", func(t *testing.T) {
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := GenerateGroupID("Test Group")
			assert.False(t, ids[string(id)], "Duplicate ID generated: %s", id)
			ids[string(id)] = true
		}
	})
}

// Test Agent Membership Management
func TestAgentMembershipManagement(t *testing.T) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	require.NoError(t, err)

	agentID1 := AgentID("agent-001")
	agentID2 := AgentID("agent-002")
	agentID3 := AgentID("agent-003")

	t.Run("Add agents to group", func(t *testing.T) {
		beforeUpdate := group.UpdatedAt

		// Add first agent
		err := group.AddAgent(agentID1)
		assert.NoError(t, err)
		assert.Equal(t, 1, group.MemberCount)
		assert.Contains(t, group.AgentIDs, agentID1)
		assert.True(t, group.UpdatedAt.After(beforeUpdate))

		// Add second agent
		err = group.AddAgent(agentID2)
		assert.NoError(t, err)
		assert.Equal(t, 2, group.MemberCount)
		assert.Contains(t, group.AgentIDs, agentID1)
		assert.Contains(t, group.AgentIDs, agentID2)

		// Add third agent
		err = group.AddAgent(agentID3)
		assert.NoError(t, err)
		assert.Equal(t, 3, group.MemberCount)
		assert.Contains(t, group.AgentIDs, agentID3)
	})

	t.Run("Add duplicate agent", func(t *testing.T) {
		err := group.AddAgent(agentID1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "agent agent-001 is already in the group")
		assert.Equal(t, 3, group.MemberCount) // Count should not change
	})

	t.Run("Check agent membership", func(t *testing.T) {
		assert.True(t, group.HasAgent(agentID1))
		assert.True(t, group.HasAgent(agentID2))
		assert.True(t, group.HasAgent(agentID3))
		assert.False(t, group.HasAgent(AgentID("agent-999")))
	})

	t.Run("Remove agents from group", func(t *testing.T) {
		// Remove existing agent
		err := group.RemoveAgent(agentID2)
		assert.NoError(t, err)
		assert.Equal(t, 2, group.MemberCount)
		assert.Contains(t, group.AgentIDs, agentID1)
		assert.NotContains(t, group.AgentIDs, agentID2)
		assert.Contains(t, group.AgentIDs, agentID3)

		// Remove non-existing agent
		err = group.RemoveAgent(AgentID("agent-999"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "agent agent-999 not found in group")
		assert.Equal(t, 2, group.MemberCount) // Count should not change
	})
}

// Test Group Status Management
func TestGroupStatusManagement(t *testing.T) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	require.NoError(t, err)

	t.Run("Initial status", func(t *testing.T) {
		assert.Equal(t, GroupStatusActive, group.Status)
		assert.True(t, group.IsActive())
	})

	t.Run("Suspend group", func(t *testing.T) {
		beforeSuspension := time.Now()
		group.Suspend()

		assert.Equal(t, GroupStatusSuspended, group.Status)
		assert.False(t, group.IsActive())
		assert.True(t, group.UpdatedAt.After(beforeSuspension))
	})

	t.Run("Reactivate group", func(t *testing.T) {
		beforeActivation := time.Now()
		group.Activate()

		assert.Equal(t, GroupStatusActive, group.Status)
		assert.True(t, group.IsActive())
		assert.True(t, group.UpdatedAt.After(beforeActivation))
	})

	t.Run("Delete group", func(t *testing.T) {
		beforeDeletion := time.Now()
		deletedBy := "admin-user"
		group.Delete(deletedBy)

		assert.Equal(t, GroupStatusDeleted, group.Status)
		assert.False(t, group.IsActive())
		assert.NotNil(t, group.DeletedAt)
		assert.True(t, group.DeletedAt.After(beforeDeletion))
		assert.Equal(t, deletedBy, group.DeletedBy)
		assert.True(t, group.UpdatedAt.After(beforeDeletion))
	})
}

// Test Health Statistics Management
func TestHealthStatistics(t *testing.T) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	require.NoError(t, err)

	t.Run("Update health stats", func(t *testing.T) {
		beforeUpdate := time.Now()
		group.UpdateHealthStats(8, 2)

		assert.Equal(t, 8, group.HealthyAgents)
		assert.Equal(t, 2, group.UnhealthyAgents)
		assert.True(t, group.UpdatedAt.After(beforeUpdate))
	})

	t.Run("Calculate health percentage", func(t *testing.T) {
		// Add 10 agents to the group
		for i := 1; i <= 10; i++ {
			group.AddAgent(AgentID(fmt.Sprintf("agent-%03d", i)))
		}

		group.UpdateHealthStats(8, 2)
		healthPercentage := group.GetHealthPercentage()
		assert.Equal(t, 80.0, healthPercentage)

		// Test with all healthy
		group.UpdateHealthStats(10, 0)
		healthPercentage = group.GetHealthPercentage()
		assert.Equal(t, 100.0, healthPercentage)

		// Test with no healthy agents
		group.UpdateHealthStats(0, 10)
		healthPercentage = group.GetHealthPercentage()
		assert.Equal(t, 0.0, healthPercentage)
	})

	t.Run("Empty group health percentage", func(t *testing.T) {
		emptyGroup, err := NewAgentGroup("Empty Group", GroupTypeStatic, "Empty group")
		require.NoError(t, err)

		healthPercentage := emptyGroup.GetHealthPercentage()
		assert.Equal(t, 0.0, healthPercentage)
	})
}

// Test Tag Management
func TestTagManagement(t *testing.T) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	require.NoError(t, err)

	t.Run("Add tags", func(t *testing.T) {
		beforeUpdate := time.Now()
		group.AddTag("environment", "production")
		group.AddTag("region", "us-west-2")
		group.AddTag("team", "infrastructure")

		assert.Equal(t, "production", group.Tags["environment"])
		assert.Equal(t, "us-west-2", group.Tags["region"])
		assert.Equal(t, "infrastructure", group.Tags["team"])
		assert.True(t, group.UpdatedAt.After(beforeUpdate))
	})

	t.Run("Check if group has specific tags", func(t *testing.T) {
		assert.True(t, group.HasTag("environment", "production"))
		assert.True(t, group.HasTag("region", "us-west-2"))
		assert.False(t, group.HasTag("environment", "staging"))
		assert.False(t, group.HasTag("nonexistent", "value"))
	})

	t.Run("Remove tags", func(t *testing.T) {
		beforeUpdate := time.Now()
		group.RemoveTag("region")

		assert.NotContains(t, group.Tags, "region")
		assert.Contains(t, group.Tags, "environment")
		assert.True(t, group.UpdatedAt.After(beforeUpdate))

		// Remove non-existent tag should not error
		group.RemoveTag("nonexistent")
	})

	t.Run("Add tag to nil map", func(t *testing.T) {
		newGroup, err := NewAgentGroup("New Group", GroupTypeStatic, "Test")
		require.NoError(t, err)
		newGroup.Tags = nil

		newGroup.AddTag("test", "value")
		assert.NotNil(t, newGroup.Tags)
		assert.Equal(t, "value", newGroup.Tags["test"])
	})
}

// Test Group Validation
func TestGroupValidation(t *testing.T) {
	tests := []struct {
		name        string
		setupGroup  func() *AgentGroup
		wantError   bool
		errorSubstr string
	}{
		{
			name: "Valid group",
			setupGroup: func() *AgentGroup {
				group, _ := NewAgentGroup("Valid Group", GroupTypeStatic, "Valid description")
				return group
			},
			wantError: false,
		},
		{
			name: "Empty group ID",
			setupGroup: func() *AgentGroup {
				group, _ := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
				group.ID = ""
				return group
			},
			wantError:   true,
			errorSubstr: "group ID cannot be empty",
		},
		{
			name: "Empty group name",
			setupGroup: func() *AgentGroup {
				group, _ := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
				group.Name = ""
				return group
			},
			wantError:   true,
			errorSubstr: "group name cannot be empty",
		},
		{
			name: "Short group name",
			setupGroup: func() *AgentGroup {
				group, _ := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
				group.Name = "ab"
				return group
			},
			wantError:   true,
			errorSubstr: "group name must be between 3 and 100 characters",
		},
		{
			name: "Long group name",
			setupGroup: func() *AgentGroup {
				group, _ := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
				group.Name = fmt.Sprintf("%0101s", "a") // 101 characters
				return group
			},
			wantError:   true,
			errorSubstr: "group name must be between 3 and 100 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group := tt.setupGroup()
			err := group.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorSubstr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test Group Constants
func TestGroupConstants(t *testing.T) {
	t.Run("Group type constants", func(t *testing.T) {
		assert.Equal(t, "static", string(GroupTypeStatic))
		assert.Equal(t, "dynamic", string(GroupTypeDynamic))
		assert.Equal(t, "temporary", string(GroupTypeTemporary))
		assert.Equal(t, "policy", string(GroupTypePolicy))
	})

	t.Run("Group status constants", func(t *testing.T) {
		assert.Equal(t, "active", string(GroupStatusActive))
		assert.Equal(t, "inactive", string(GroupStatusInactive))
		assert.Equal(t, "suspended", string(GroupStatusSuspended))
		assert.Equal(t, "deleted", string(GroupStatusDeleted))
	})
}

// Test Complex Structures
func TestMonitoringSettings(t *testing.T) {
	t.Run("MonitoringSettings initialization", func(t *testing.T) {
		settings := MonitoringSettings{
			Enabled:           true,
			MetricsCollection: true,
			LogCollection:     false,
			HealthChecks:      true,
			AlertsEnabled:     true,
			RetentionDays:     60,
			ExcludedMetrics:   []string{"debug_metrics", "verbose_logs"},
		}

		assert.True(t, settings.Enabled)
		assert.True(t, settings.MetricsCollection)
		assert.False(t, settings.LogCollection)
		assert.True(t, settings.HealthChecks)
		assert.True(t, settings.AlertsEnabled)
		assert.Equal(t, 60, settings.RetentionDays)
		assert.Contains(t, settings.ExcludedMetrics, "debug_metrics")
	})
}

func TestAlertingRule(t *testing.T) {
	t.Run("AlertingRule initialization", func(t *testing.T) {
		rule := AlertingRule{
			Name:      "High CPU Usage",
			Condition: "cpu_usage > 90",
			Severity:  "critical",
			Threshold: 90.0,
			Duration:  300, // 5 minutes
			Actions:   []string{"email", "slack", "webhook"},
			Metadata:  map[string]string{"team": "sre", "runbook": "cpu-high.md"},
			Enabled:   true,
		}

		assert.Equal(t, "High CPU Usage", rule.Name)
		assert.Equal(t, "cpu_usage > 90", rule.Condition)
		assert.Equal(t, "critical", rule.Severity)
		assert.Equal(t, 90.0, rule.Threshold)
		assert.Equal(t, 300, rule.Duration)
		assert.Contains(t, rule.Actions, "email")
		assert.Equal(t, "sre", rule.Metadata["team"])
		assert.True(t, rule.Enabled)
	})
}

func TestMaintenanceWindow(t *testing.T) {
	t.Run("MaintenanceWindow initialization", func(t *testing.T) {
		startTime := time.Now().Add(time.Hour)
		endTime := startTime.Add(2 * time.Hour)

		window := MaintenanceWindow{
			Name:           "Weekly Maintenance",
			Description:    "Weekly system maintenance window",
			StartTime:      startTime,
			EndTime:        endTime,
			Recurring:      true,
			RecurrenceRule: "FREQ=WEEKLY;BYDAY=SU;BYHOUR=2",
		}

		assert.Equal(t, "Weekly Maintenance", window.Name)
		assert.Equal(t, "Weekly system maintenance window", window.Description)
		assert.Equal(t, startTime, window.StartTime)
		assert.Equal(t, endTime, window.EndTime)
		assert.True(t, window.Recurring)
		assert.Equal(t, "FREQ=WEEKLY;BYDAY=SU;BYHOUR=2", window.RecurrenceRule)
	})
}

func TestGroupCriteria(t *testing.T) {
	t.Run("GroupCriteria initialization", func(t *testing.T) {
		criteria := GroupCriteria{
			Field:    "platform.os",
			Operator: "equals",
			Value:    "Linux",
			Weight:   1.0,
		}

		assert.Equal(t, "platform.os", criteria.Field)
		assert.Equal(t, "equals", criteria.Operator)
		assert.Equal(t, "Linux", criteria.Value)
		assert.Equal(t, 1.0, criteria.Weight)
	})
}

// Benchmark tests for performance
func BenchmarkNewAgentGroup(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAddAgent(b *testing.B) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agentID := AgentID(fmt.Sprintf("agent-%d", i))
		err := group.AddAgent(agentID)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHasAgent(b *testing.B) {
	group, err := NewAgentGroup("Test Group", GroupTypeStatic, "Test description")
	if err != nil {
		b.Fatal(err)
	}

	// Add 1000 agents
	for i := 0; i < 1000; i++ {
		group.AddAgent(AgentID(fmt.Sprintf("agent-%d", i)))
	}

	testAgentID := AgentID("agent-500")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = group.HasAgent(testAgentID)
	}
}
