## Version 0.4.4 (2025-09-06)

### Fixed
- Fixed failing test TestIPPool_findNextAvailableIP by correcting getLastUsableIP calculation for /30 networks
- Refactored all files exceeding 500 lines to pass quality gates:
  - Split dns_config_test.go into 3 focused test files
  - Split interface_manager_test.go into core test file
  - Split ip_pool_manager.go into core and utils files
  - Split dns_manager.go into core and utils files  
  - Split ip_pool_test.go and peer_test.go into smaller parts

### Changed
- All code files now comply with 500-line limit requirement
- Dynamic IP configuration system replaces hardcoded values for ULTRATHINK compliance
- Improved modular test organization for better maintainability
