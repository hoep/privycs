package validation

import (
	"fmt"
	"regexp"

	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// patternMatcher implements PatternMatcher interface
type patternMatcher struct {
	emailRegex *regexp.Regexp
	uuidRegex  *regexp.Regexp
	ipRegex    *regexp.Regexp
}

// NewPatternMatcher creates new pattern matcher
func NewPatternMatcher() services.PatternMatcher {
	return &patternMatcher{
		emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		uuidRegex:  regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`),
		ipRegex:    regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`),
	}
}

// MatchEmail validates email format
func (pm *patternMatcher) MatchEmail(email string) bool {
	return pm.emailRegex.MatchString(email)
}

// MatchUUID validates UUID format
func (pm *patternMatcher) MatchUUID(uuid string) bool {
	return pm.uuidRegex.MatchString(uuid)
}

// MatchIP validates IP address format
func (pm *patternMatcher) MatchIP(ip string) bool {
	return pm.ipRegex.MatchString(ip)
}

// MatchPattern validates against custom pattern
func (pm *patternMatcher) MatchPattern(value, pattern string) (bool, error) {
	matched, err := regexp.MatchString(pattern, value)
	if err != nil {
		return false, fmt.Errorf("invalid regex pattern '%s': %w", pattern, err)
	}
	return matched, nil
}
