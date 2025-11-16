package main

import (
	"os/exec"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// getCollectionsCount counts installed CrowdSec collections
func getCollectionsCount() int {
	cmd := exec.Command("sudo", "cscli", "collections", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get collections: %v", err)
		return 0
	}

	lines := strings.Split(string(output), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}
		count++
	}
	return count
}

// getCollectionsList returns full list of installed CrowdSec collections
func getCollectionsList() []map[string]interface{} {
	cmd := exec.Command("sudo", "cscli", "collections", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get collections list: %v", err)
		return []map[string]interface{}{}
	}

	lines := strings.Split(string(output), "\n")
	var collections []map[string]interface{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}

		// Parse CSV format: name,status,version,description
		fields := strings.SplitN(line, ",", 4)
		if len(fields) >= 4 {
			collection := map[string]interface{}{
				"name":        fields[0],
				"status":      fields[1],
				"version":     fields[2],
				"description": fields[3],
			}
			collections = append(collections, collection)
		}
	}

	return collections
}

// getScenariosCount counts installed CrowdSec scenarios
func getScenariosCount() int {
	cmd := exec.Command("sudo", "cscli", "scenarios", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get scenarios: %v", err)
		return 0
	}

	lines := strings.Split(string(output), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}
		count++
	}
	return count
}

// getScenariosList returns full list of installed CrowdSec scenarios
func getScenariosList() []map[string]interface{} {
	cmd := exec.Command("sudo", "cscli", "scenarios", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get scenarios list: %v", err)
		return []map[string]interface{}{}
	}

	lines := strings.Split(string(output), "\n")
	var scenarios []map[string]interface{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}

		// Parse CSV format: name,status,version,description
		fields := strings.SplitN(line, ",", 4)
		if len(fields) >= 4 {
			scenario := map[string]interface{}{
				"name":        fields[0],
				"status":      fields[1],
				"version":     fields[2],
				"description": fields[3],
			}
			scenarios = append(scenarios, scenario)
		}
	}

	return scenarios
}

// parseInt safely parses an integer from interface{}
func parseInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		i, _ := strconv.Atoi(v)
		return i
	default:
		return 0
	}
}
