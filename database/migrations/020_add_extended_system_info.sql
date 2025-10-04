-- Add extended system information columns to system_metrics_timeseries
-- These columns store relatively static system information for display purposes

ALTER TABLE system_metrics_timeseries
ADD COLUMN IF NOT EXISTS system_os_name VARCHAR(255) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_os_version VARCHAR(255) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_kernel_version VARCHAR(255) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_architecture VARCHAR(50) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_cpu_model VARCHAR(255) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_cpu_cores_physical INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS system_cpu_threads_logical INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS system_primary_interface VARCHAR(100) DEFAULT '',
ADD COLUMN IF NOT EXISTS system_root_disk_usage_gb DECIMAL(10,2) DEFAULT 0,
ADD COLUMN IF NOT EXISTS system_root_disk_total_gb DECIMAL(10,2) DEFAULT 0;

-- Add comments for documentation
COMMENT ON COLUMN system_metrics_timeseries.system_os_name IS 'Operating System name (e.g., Ubuntu, Debian)';
COMMENT ON COLUMN system_metrics_timeseries.system_os_version IS 'Operating System version';
COMMENT ON COLUMN system_metrics_timeseries.system_kernel_version IS 'Linux kernel version';
COMMENT ON COLUMN system_metrics_timeseries.system_architecture IS 'System architecture (e.g., amd64, arm64)';
COMMENT ON COLUMN system_metrics_timeseries.system_cpu_model IS 'CPU model name';
COMMENT ON COLUMN system_metrics_timeseries.system_cpu_cores_physical IS 'Number of physical CPU cores';
COMMENT ON COLUMN system_metrics_timeseries.system_cpu_threads_logical IS 'Number of logical CPU threads';
COMMENT ON COLUMN system_metrics_timeseries.system_primary_interface IS 'Primary network interface name';
COMMENT ON COLUMN system_metrics_timeseries.system_root_disk_usage_gb IS 'Root partition disk usage in GB';
COMMENT ON COLUMN system_metrics_timeseries.system_root_disk_total_gb IS 'Root partition total size in GB';
