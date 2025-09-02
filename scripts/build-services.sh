#!/bin/bash
# =============================================================================
# Privycs Enterprise VPN Management Platform
# Optimized Docker Build Script - MEGATHINK Multi-Stage Optimization
# Target: < 100MB per service | Security: Distroless runtime
# =============================================================================

set -euo pipefail

# ANSI Colors for output
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly PURPLE='\033[0;35m'
readonly CYAN='\033[0;36m'
readonly NC='\033[0m' # No Color

# Configuration
readonly PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly VERSION="${VERSION:-v0.1.4}"
readonly BUILD_TIME="$(date -u +'%Y-%m-%dT%H:%M:%SZ')"
readonly REGISTRY="${REGISTRY:-privycs}"
readonly PARALLEL_BUILDS="${PARALLEL_BUILDS:-3}"

# Services to build
readonly SERVICES=(
    "api-gateway"
    "user-service" 
    "security-service"
    "orchestrator-service"
    "monitoring-service"
    "analytics-service"
    "notification-service"
    "worker-service"
    "agent-registry"
)

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_header() {
    echo -e "${PURPLE}[MEGATHINK]${NC} $1"
}

# Build function for individual service
build_service() {
    local service="$1"
    local start_time
    local end_time
    local build_duration
    local image_size
    
    start_time=$(date +%s)
    
    log_info "Building ${service}..."
    
    # Build with optimizations
    if docker build \
        --no-cache \
        --build-arg SERVICE_NAME="${service}" \
        --build-arg VERSION="${VERSION}" \
        --build-arg BUILD_TIME="${BUILD_TIME}" \
        --tag "${REGISTRY}/${service}:${VERSION}" \
        --tag "${REGISTRY}/${service}:latest" \
        --file "./services/${service}/Dockerfile" \
        . > "/tmp/${service}_build.log" 2>&1; then
        
        end_time=$(date +%s)
        build_duration=$((end_time - start_time))
        image_size=$(docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}" | grep "${REGISTRY}/${service}:${VERSION}" | awk '{print $2}')
        
        log_success "${service} built in ${build_duration}s | Size: ${image_size}"
        
        # Verify size compliance (< 100MB)
        size_mb=$(docker inspect "${REGISTRY}/${service}:${VERSION}" --format='{{.Size}}' | awk '{print int($1/1024/1024)}')
        if [ "${size_mb}" -gt 100 ]; then
            log_warning "${service} exceeds 100MB target: ${size_mb}MB"
        else
            log_success "${service} meets size target: ${size_mb}MB"
        fi
        
    else
        log_error "${service} build failed! Check /tmp/${service}_build.log"
        return 1
    fi
}

# Parallel build function
build_parallel() {
    local pids=()
    local failed_services=()
    local successful_services=()
    
    log_header "Starting parallel builds (max ${PARALLEL_BUILDS} concurrent)"
    
    for service in "${SERVICES[@]}"; do
        # Limit concurrent builds
        while [ ${#pids[@]} -ge "${PARALLEL_BUILDS}" ]; do
            for i in "${!pids[@]}"; do
                if ! kill -0 "${pids[$i]}" 2>/dev/null; then
                    wait "${pids[$i]}"
                    if [ $? -eq 0 ]; then
                        successful_services+=("${service}")
                    else
                        failed_services+=("${service}")
                    fi
                    unset 'pids[i]'
                fi
            done
            pids=("${pids[@]}")  # Reindex array
            sleep 1
        done
        
        # Start build in background
        build_service "${service}" &
        pids+=($!)
    done
    
    # Wait for remaining builds
    for pid in "${pids[@]}"; do
        wait "${pid}"
    done
    
    # Report results
    log_header "Build Summary"
    log_success "Successfully built: ${#successful_services[@]} services"
    if [ ${#failed_services[@]} -gt 0 ]; then
        log_error "Failed builds: ${failed_services[*]}"
        return 1
    fi
}

# Security scan function
security_scan() {
    log_header "Running security scans on built images"
    
    for service in "${SERVICES[@]}"; do
        log_info "Scanning ${service}..."
        
        # Use Trivy for vulnerability scanning
        if command -v trivy &> /dev/null; then
            trivy image --exit-code 1 --severity HIGH,CRITICAL "${REGISTRY}/${service}:${VERSION}" || {
                log_warning "${service} has HIGH/CRITICAL vulnerabilities"
            }
        else
            log_warning "Trivy not found - install for security scanning"
        fi
    done
}

# Cleanup function
cleanup() {
    log_info "Cleaning up build artifacts..."
    rm -f /tmp/*_build.log
    docker system prune -f --filter "label=stage=builder" &>/dev/null || true
}

# Main execution
main() {
    cd "${PROJECT_ROOT}"
    
    log_header "Privycs MEGATHINK Container Build System"
    log_info "Project: ${PROJECT_ROOT}"
    log_info "Version: ${VERSION}"
    log_info "Registry: ${REGISTRY}"
    log_info "Services: ${#SERVICES[@]}"
    
    # Pre-build checks
    if ! command -v docker &> /dev/null; then
        log_error "Docker not found! Install Docker first."
        exit 1
    fi
    
    # Build services
    if build_parallel; then
        log_success "All services built successfully!"
        
        # Security scanning
        security_scan
        
        # Generate build report
        log_header "Build Report"
        docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}\t{{.CreatedAt}}" | grep "${REGISTRY}/"
        
        log_success "MEGATHINK build completed! 🚀"
        
    else
        log_error "Some builds failed!"
        cleanup
        exit 1
    fi
    
    cleanup
}

# Trap cleanup on exit
trap cleanup EXIT

# Run main function
main "$@"