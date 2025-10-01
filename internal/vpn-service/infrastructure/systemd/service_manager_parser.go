package systemd

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// parseServiceShow parses systemctl show output
func (sm *ServiceManager) parseServiceShow(serviceName, output string) (*ServiceInfo, error) {
	service := &ServiceInfo{
		Name:       serviceName,
		Properties: make(map[string]string),
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		service.Properties[key] = value

		// Parse key fields
		switch key {
		case "Id":
			service.Unit = value
		case "LoadState":
			service.LoadState = value
		case "ActiveState":
			service.ActiveState = value
		case "SubState":
			service.SubState = value
		case "Description":
			service.Description = value
		case "ExecMainPID":
			if pid, err := strconv.Atoi(value); err == nil {
				service.ExecMainPID = pid
			}
		case "MainPID":
			if pid, err := strconv.Atoi(value); err == nil {
				service.MainPID = pid
			}
		case "ActiveEnterTimestamp":
			if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", value); err == nil {
				service.ActiveTime = t
			}
		case "InactiveEnterTimestamp":
			if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", value); err == nil {
				service.InactiveTime = t
			}
		}
	}

	return service, nil
}

// parseServiceList parses systemctl list-units output
func (sm *ServiceManager) parseServiceList(output string) ([]*ServiceInfo, error) {
	var services []*ServiceInfo

	// Skip header lines
	lines := strings.Split(output, "\n")
	var dataLines []string
	headerFound := false

	for _, line := range lines {
		if strings.Contains(line, "UNIT") && strings.Contains(line, "LOAD") {
			headerFound = true
			continue
		}
		if headerFound && strings.TrimSpace(line) != "" {
			if strings.Contains(line, "LOAD") || strings.Contains(line, "listed.") {
				break
			}
			dataLines = append(dataLines, line)
		}
	}

	// Parse service lines using regex - handle bullet points
	serviceRegex := regexp.MustCompile(`^\s*[●\*]?\s*(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(.+)$`)

	for _, line := range dataLines {
		matches := serviceRegex.FindStringSubmatch(line)
		if len(matches) == 6 {
			service := &ServiceInfo{
				Unit:        matches[1],
				Name:        matches[1],
				LoadState:   matches[2],
				ActiveState: matches[3],
				SubState:    matches[4],
				Description: matches[5],
				Properties:  make(map[string]string),
			}
			services = append(services, service)
		}
	}

	return services, nil
}
