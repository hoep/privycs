#!/bin/bash
# CLAUDE.md Compliance Checker
# Validates adherence to all verbindliche rules from CLAUDE.md

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Counters
VIOLATIONS=0
WARNINGS=0
CHECKS=0

# Function to log compliance check
log_check() {
    CHECKS=$((CHECKS + 1))
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✅ [PASS]${NC} $2"
    else
        echo -e "${RED}❌ [FAIL]${NC} $2"
        VIOLATIONS=$((VIOLATIONS + 1))
    fi
}

# Function to log warning
log_warning() {
    WARNINGS=$((WARNINGS + 1))
    echo -e "${YELLOW}⚠️  [WARN]${NC} $1"
}

# Function to log info
log_info() {
    echo -e "${BLUE}ℹ️  [INFO]${NC} $1"
}

echo -e "${BLUE}🔍 CLAUDE.MD COMPLIANCE VERIFICATION${NC}"
echo "====================================="
echo ""

# 1. COMMIT MESSAGE COMPLIANCE
echo -e "${BLUE}📝 Checking Commit Message Compliance...${NC}"
check_commit_messages() {
    # Get recent commit messages
    recent_commits=$(git log --oneline -10 --pretty=format:"%s" 2>/dev/null || echo "")
    
    if [ -n "$recent_commits" ]; then
        # Check for emojis in commit messages (ABSOLUTE PROHIBITION)
        emoji_violations=$(echo "$recent_commits" | grep -E "[\U0001F600-\U0001F64F]|[\U0001F300-\U0001F5FF]|[\U0001F680-\U0001F6FF]|[\U0001F1E0-\U0001F1FF]|[\U0001F900-\U0001F9FF]|🚀|✅|🔥|📚|⚡|🎉|🔧|🐛|✨|🔒|📊" | wc -l)
        
        if [ "$emoji_violations" -gt 0 ]; then
            log_check 1 "Commit messages must not contain emojis (ABSOLUTE PROHIBITION)"
            echo "   Found $emoji_violations commit messages with prohibited emojis"
        else
            log_check 0 "No emojis in commit messages (CLAUDE.md compliance)"
        fi
        
        # Check for unprofessional language (ABSOLUTE PROHIBITION)
        unprofessional_language=$(echo "$recent_commits" | grep -iE "(ULTRATHINK|MEGATHINK|SUPERTHINK|HYPERTHINK|GIGATHINK|TURBO|MEGA|ULTRA|HYPER|EXTREME)" | wc -l)
        
        if [ "$unprofessional_language" -gt 0 ]; then
            log_check 1 "Commit messages must use professional language only (ABSOLUTE PROHIBITION)"
            echo "   Found $unprofessional_language commit messages with unprofessional terms"
        else
            log_check 0 "Professional language in commit messages (CLAUDE.md compliance)"
        fi
        
        # Check for proper commit format
        invalid_format=$(echo "$recent_commits" | grep -v -E "^(feat|fix|docs|style|refactor|perf|test|chore|build|ci)(\(.+\))?: .+" | wc -l)
        
        if [ "$invalid_format" -gt 0 ]; then
            log_warning "Some commits don't follow conventional format (feat/fix/docs: description)"
        else
            log_check 0 "Commit messages follow conventional format"
        fi
    else
        log_info "No commits found to check"
    fi
}
check_commit_messages

echo ""

# 2. HARDCODED VALUES DETECTION (ABSOLUTE PROHIBITION)
echo -e "${BLUE}🔍 Checking for Hardcoded Values...${NC}"
check_hardcoded_values() {
    # Check for hardcoded IPs
    hardcoded_ips=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "192\.168\.\|10\.0\.\|172\.16\.\|127\.0\.0\.1" {} \; 2>/dev/null | wc -l)
    if [ "$hardcoded_ips" -gt 0 ]; then
        log_check 1 "No hardcoded IP addresses allowed (ENTERPRISE-READY requirement)"
        echo "   Found $hardcoded_ips files with hardcoded IPs"
    else
        log_check 0 "No hardcoded IP addresses found"
    fi
    
    # Check for hardcoded hostnames
    hardcoded_hosts=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "localhost\|example\.com" {} \; 2>/dev/null | wc -l)
    if [ "$hardcoded_hosts" -gt 0 ]; then
        log_warning "Hardcoded hostnames found (should use configuration)"
    else
        log_check 0 "No hardcoded hostnames found"
    fi
    
    # Check for hardcoded secrets/passwords
    secret_patterns="password.*=.*[\'\"][^\'\"]*[\'\"]|secret.*=.*[\'\"][^\'\"]*[\'\"]|token.*=.*[\'\"][^\'\"]*[\'\"]|key.*=.*[\'\"][^\'\"]*[\'\"]"
    hardcoded_secrets=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -E "$secret_patterns" {} \; 2>/dev/null | wc -l)
    if [ "$hardcoded_secrets" -gt 0 ]; then
        log_check 1 "No hardcoded secrets allowed (SECURITY requirement)"
        echo "   Found $hardcoded_secrets potential hardcoded secrets"
    else
        log_check 0 "No hardcoded secrets detected"
    fi
    
    # Check for unprofessional language in code (ABSOLUTE PROHIBITION)
    unprofessional_code=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -iE "(ULTRATHINK|MEGATHINK|SUPERTHINK|HYPERTHINK|GIGATHINK|TURBO|MEGA|ULTRA|HYPER|EXTREME)" {} \; 2>/dev/null | wc -l)
    if [ "$unprofessional_code" -gt 0 ]; then
        log_check 1 "Source code must use professional language only (ABSOLUTE PROHIBITION)"
        echo "   Found $unprofessional_code instances of unprofessional terms in code"
    else
        log_check 0 "Professional language in source code (CLAUDE.md compliance)"
    fi
}
check_hardcoded_values

echo ""

# 3. ARCHITECTURE COMPLIANCE
echo -e "${BLUE}🏗️  Checking Architecture Compliance...${NC}"
check_architecture() {
    # Check for Clean Architecture structure
    services_count=$(find services -mindepth 1 -maxdepth 1 -type d 2>/dev/null | wc -l)
    if [ "$services_count" -ge 8 ]; then
        log_check 0 "Microservices structure present (8+ services required)"
    else
        log_check 1 "Insufficient microservices ($services_count/8 minimum required)"
    fi
    
    # Check for domain/application/infrastructure separation
    clean_arch_compliant=0
    for service_dir in services/*/; do
        if [ -d "$service_dir" ]; then
            if [ -d "$service_dir/domain" ] && [ -d "$service_dir/application" ] && [ -d "$service_dir/infrastructure" ]; then
                clean_arch_compliant=$((clean_arch_compliant + 1))
            fi
        fi
    done
    
    if [ "$clean_arch_compliant" -gt 0 ]; then
        log_check 0 "Clean Architecture structure found in services"
    else
        log_warning "Clean Architecture structure not yet implemented"
    fi
    
    # Check for agent architecture
    if [ -d "agent" ]; then
        log_check 0 "Agent architecture present"
    else
        log_warning "Agent architecture directory not found"
    fi
}
check_architecture

echo ""

# 4. SECURITY COMPLIANCE
echo -e "${BLUE}🔒 Checking Security Compliance...${NC}"
check_security() {
    # Check for security scanning files
    if [ -f ".github/workflows/security-scan.yml" ] || [ -f ".github/workflows/security.yml" ]; then
        log_check 0 "Security scanning workflow present"
    else
        log_warning "Security scanning workflow not configured"
    fi
    
    # Check for HTTPS enforcement
    http_usage=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "http://" {} \; 2>/dev/null | wc -l)
    if [ "$http_usage" -gt 0 ]; then
        log_warning "HTTP usage found (should use HTTPS in production)"
    else
        log_check 0 "No HTTP usage found"
    fi
    
    # Check for proper error handling
    unhandled_errors=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "_, err := " {} \; -exec grep -L "if err != nil" {} \; 2>/dev/null | wc -l)
    if [ "$unhandled_errors" -gt 0 ]; then
        log_warning "Potential unhandled errors found"
    else
        log_check 0 "Error handling appears consistent"
    fi
    
    # Check for SQL injection protection
    sql_queries=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "Query\|Exec" {} \; 2>/dev/null)
    if [ -n "$sql_queries" ]; then
        unsafe_queries=$(echo "$sql_queries" | xargs grep -l "fmt.Sprintf.*Query\|fmt.Sprintf.*Exec" 2>/dev/null | wc -l)
        if [ "$unsafe_queries" -gt 0 ]; then
            log_check 1 "Potential SQL injection vulnerabilities found"
        else
            log_check 0 "No obvious SQL injection vulnerabilities"
        fi
    fi
}
check_security

echo ""

# 5. TESTING COMPLIANCE
echo -e "${BLUE}🧪 Checking Testing Compliance...${NC}"
check_testing() {
    # Check for test files
    test_files=$(find . -name "*_test.go" -not -path "./vendor/*" | wc -l)
    go_files=$(find . -name "*.go" -not -path "./vendor/*" -not -name "*_test.go" | wc -l)
    
    if [ "$go_files" -gt 0 ]; then
        test_ratio=$(echo "scale=2; $test_files / $go_files * 100" | bc -l 2>/dev/null || echo "0")
        if (( $(echo "$test_ratio > 20" | bc -l 2>/dev/null) )); then
            log_check 0 "Adequate test file coverage ($test_files test files for $go_files source files)"
        else
            log_check 1 "Insufficient test files ($test_files/$go_files = ${test_ratio}%)"
        fi
    fi
    
    # Check for coverage configuration
    if grep -q "coverage" go.mod 2>/dev/null || [ -f "coverage.out" ]; then
        log_check 0 "Test coverage configuration present"
    else
        log_warning "Test coverage not configured"
    fi
    
    # Check for benchmark tests
    benchmark_tests=$(find . -name "*_test.go" -not -path "./vendor/*" -exec grep -l "func Benchmark" {} \; | wc -l)
    if [ "$benchmark_tests" -gt 0 ]; then
        log_check 0 "Benchmark tests present"
    else
        log_warning "No benchmark tests found"
    fi
}
check_testing

echo ""

# 6. PERFORMANCE COMPLIANCE
echo -e "${BLUE}⚡ Checking Performance Compliance...${NC}"
check_performance() {
    # Check for context usage
    context_usage=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "context\." {} \; | wc -l)
    if [ "$context_usage" -gt 0 ]; then
        log_check 0 "Context usage found (good for timeouts/cancellation)"
    else
        log_warning "No context usage found (recommended for API handlers)"
    fi
    
    # Check for connection pooling
    pool_usage=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "Pool\|pool" {} \; | wc -l)
    if [ "$pool_usage" -gt 0 ]; then
        log_check 0 "Connection pooling patterns found"
    else
        log_warning "No connection pooling found"
    fi
    
    # Check for caching patterns
    cache_usage=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -l "Cache\|cache\|Redis\|redis" {} \; | wc -l)
    if [ "$cache_usage" -gt 0 ]; then
        log_check 0 "Caching patterns found"
    else
        log_warning "No caching implementation found"
    fi
}
check_performance

echo ""

# 7. DOCUMENTATION COMPLIANCE
echo -e "${BLUE}📚 Checking Documentation Compliance...${NC}"
check_documentation() {
    # Check for README
    if [ -f "README.md" ]; then
        log_check 0 "README.md present"
    else
        log_check 1 "README.md missing (required)"
    fi
    
    # Check for CLAUDE.md
    if [ -f "CLAUDE.md" ]; then
        log_check 0 "CLAUDE.md present"
    else
        log_check 1 "CLAUDE.md missing (mandatory compliance document)"
    fi
    
    # Check for API documentation
    if [ -f "docs/api.md" ] || find . -name "*.swagger.json" -o -name "*.openapi.yml" | head -1 | read; then
        log_check 0 "API documentation found"
    else
        log_warning "API documentation not found"
    fi
    
    # Check for godoc comments
    public_functions=$(find . -name "*.go" -not -path "./vendor/*" -not -name "*_test.go" -exec grep -c "^func [A-Z]" {} \; 2>/dev/null | awk '{sum += $1} END {print sum+0}')
    documented_functions=$(find . -name "*.go" -not -path "./vendor/*" -not -name "*_test.go" -exec grep -B1 "^func [A-Z]" {} \; 2>/dev/null | grep -c "^//" | awk '{print $1+0}')
    
    if [ "$public_functions" -gt 0 ]; then
        if [ "$documented_functions" -ge $(( public_functions * 80 / 100 )) ]; then
            log_check 0 "Good documentation coverage for public functions"
        else
            log_warning "Low documentation coverage ($documented_functions/$public_functions public functions documented)"
        fi
    fi
}
check_documentation

echo ""

# 8. COMPLIANCE FRAMEWORKS
echo -e "${BLUE}⚖️  Checking Compliance Framework Implementation...${NC}"
check_compliance_frameworks() {
    # Check for GDPR implementations
    gdpr_patterns="gdpr\|consent\|data.*subject\|privacy.*policy\|data.*retention"
    gdpr_impl=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -il "$gdpr_patterns" {} \; | wc -l)
    if [ "$gdpr_impl" -gt 0 ]; then
        log_check 0 "GDPR implementation patterns found"
    else
        log_warning "No GDPR implementation patterns found"
    fi
    
    # Check for audit logging
    audit_patterns="audit\|log.*action\|security.*event"
    audit_impl=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -il "$audit_patterns" {} \; | wc -l)
    if [ "$audit_impl" -gt 0 ]; then
        log_check 0 "Audit logging patterns found"
    else
        log_warning "No audit logging patterns found"
    fi
    
    # Check for encryption patterns
    crypto_patterns="encrypt\|decrypt\|cipher\|crypto\|aes\|rsa"
    crypto_impl=$(find . -name "*.go" -not -path "./vendor/*" -exec grep -il "$crypto_patterns" {} \; | wc -l)
    if [ "$crypto_impl" -gt 0 ]; then
        log_check 0 "Encryption patterns found"
    else
        log_warning "No encryption patterns found"
    fi
}
check_compliance_frameworks

echo ""
echo "====================================="
echo -e "${BLUE}📊 COMPLIANCE SUMMARY${NC}"
echo "====================================="

if [ "$VIOLATIONS" -eq 0 ]; then
    echo -e "${GREEN}🎉 COMPLIANCE STATUS: PASSING${NC}"
    echo -e "${GREEN}✅ All mandatory CLAUDE.md requirements met${NC}"
else
    echo -e "${RED}❌ COMPLIANCE STATUS: VIOLATIONS FOUND${NC}"
    echo -e "${RED}⚠️  $VIOLATIONS mandatory requirements violated${NC}"
fi

echo ""
echo "📋 Summary:"
echo "  • Total checks run: $CHECKS"
echo "  • Violations: $VIOLATIONS"
echo "  • Warnings: $WARNINGS"
echo "  • Passed: $((CHECKS - VIOLATIONS))"

echo ""
if [ "$VIOLATIONS" -gt 0 ]; then
    echo -e "${RED}🚫 ACTION REQUIRED: Fix violations before proceeding${NC}"
    echo -e "${RED}   All CLAUDE.md rules are VERBINDLICH (mandatory)${NC}"
    exit 1
else
    echo -e "${GREEN}✅ ULTRATHINK COMPLIANCE ACHIEVED${NC}"
    echo -e "${GREEN}   Ready for enterprise deployment${NC}"
fi

echo ""
echo "====================================="