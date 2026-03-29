// ============================================================================
// Privycs VPN Desktop Client - Direct WireGuard Control
// ============================================================================
// No daemon, no IPC. Tauri calls wireguard.exe directly.
// Simple, stable, predictable.

use serde::{Deserialize, Serialize};
use std::path::PathBuf;
use std::process::Command;
use std::sync::Mutex;
use tauri::{Manager, State};

// ============================================================================
// App State
// ============================================================================

struct AppState {
    config_dir: Mutex<PathBuf>,
    tunnel_name: Mutex<String>,
}

#[derive(Debug, Serialize, Deserialize)]
struct VpnStatus {
    connected: bool,
    tunnel_name: String,
    config_loaded: bool,
    config_filename: String,
    endpoint: String,
    address: String,
    dns: String,
    allowed_ips: String,
    transfer_rx: String,
    transfer_tx: String,
    last_handshake: String,
    wireguard_installed: bool,
}

// ============================================================================
// Config directory
// ============================================================================

fn get_config_dir() -> PathBuf {
    let appdata = std::env::var("APPDATA").unwrap_or_else(|_| {
        let home = std::env::var("USERPROFILE").unwrap_or_else(|_| ".".to_string());
        format!("{}\\AppData\\Roaming", home)
    });
    let dir = PathBuf::from(appdata).join("privycs-vpn");
    let _ = std::fs::create_dir_all(&dir);
    dir
}

fn get_conf_path(config_dir: &PathBuf) -> PathBuf {
    config_dir.join("privycs0.conf")
}

fn get_state_path(config_dir: &PathBuf) -> PathBuf {
    config_dir.join("state.json")
}

// ============================================================================
// WireGuard binary detection
// ============================================================================

fn find_wireguard_exe() -> Option<String> {
    let paths = [
        r"C:\Program Files\WireGuard\wireguard.exe",
        r"C:\Program Files (x86)\WireGuard\wireguard.exe",
    ];
    for p in &paths {
        if std::path::Path::new(p).exists() {
            return Some(p.to_string());
        }
    }
    None
}

fn find_wg_exe() -> Option<String> {
    let paths = [
        r"C:\Program Files\WireGuard\wg.exe",
        r"C:\Program Files (x86)\WireGuard\wg.exe",
    ];
    for p in &paths {
        if std::path::Path::new(p).exists() {
            return Some(p.to_string());
        }
    }
    None
}

// ============================================================================
// Parse WireGuard config fields
// ============================================================================

fn parse_conf_field(content: &str, field: &str) -> String {
    for line in content.lines() {
        let trimmed = line.trim();
        if let Some(rest) = trimmed.strip_prefix(field) {
            if let Some(value) = rest.strip_prefix('=').or_else(|| rest.strip_prefix(" =")) {
                return value.trim().to_string();
            }
        }
    }
    String::new()
}

// ============================================================================
// Tauri Commands
// ============================================================================

#[tauri::command]
fn vpn_status(state: State<AppState>) -> VpnStatus {
    let config_dir = state.config_dir.lock().unwrap();
    let tunnel_name = state.tunnel_name.lock().unwrap();
    let conf_path = get_conf_path(&config_dir);

    let mut status = VpnStatus {
        connected: false,
        tunnel_name: tunnel_name.clone(),
        config_loaded: conf_path.exists(),
        config_filename: String::new(),
        endpoint: String::new(),
        address: String::new(),
        dns: String::new(),
        allowed_ips: String::new(),
        transfer_rx: String::new(),
        transfer_tx: String::new(),
        last_handshake: String::new(),
        wireguard_installed: find_wireguard_exe().is_some(),
    };

    // Load saved state (config filename)
    if let Ok(data) = std::fs::read_to_string(get_state_path(&config_dir)) {
        if let Ok(saved) = serde_json::from_str::<serde_json::Value>(&data) {
            status.config_filename = saved["filename"].as_str().unwrap_or("").to_string();
        }
    }

    // Parse config fields
    if let Ok(content) = std::fs::read_to_string(&conf_path) {
        status.endpoint = parse_conf_field(&content, "Endpoint");
        status.address = parse_conf_field(&content, "Address");
        status.dns = parse_conf_field(&content, "DNS");
        status.allowed_ips = parse_conf_field(&content, "AllowedIPs");
    }

    // Check if tunnel service is running
    if let Ok(output) = Command::new("sc")
        .args(["query", &format!("WireGuardTunnel${}", tunnel_name)])
        .output()
    {
        let out = String::from_utf8_lossy(&output.stdout);
        status.connected = out.contains("RUNNING");
    }

    // Get transfer stats via wg.exe
    if status.connected {
        if let Some(wg) = find_wg_exe() {
            if let Ok(output) = Command::new(wg).args(["show", &tunnel_name]).output() {
                let out = String::from_utf8_lossy(&output.stdout);
                for line in out.lines() {
                    let trimmed = line.trim();
                    if trimmed.starts_with("transfer:") {
                        let parts: Vec<&str> =
                            trimmed.trim_start_matches("transfer:").split(',').collect();
                        if parts.len() >= 1 {
                            status.transfer_rx = parts[0].trim().to_string();
                        }
                        if parts.len() >= 2 {
                            status.transfer_tx = parts[1].trim().to_string();
                        }
                    }
                    if trimmed.starts_with("latest handshake:") {
                        status.last_handshake = trimmed
                            .trim_start_matches("latest handshake:")
                            .trim()
                            .to_string();
                    }
                    if trimmed.starts_with("endpoint:") {
                        status.endpoint = trimmed
                            .trim_start_matches("endpoint:")
                            .trim()
                            .to_string();
                    }
                }
            }
        }
    }

    status
}

#[tauri::command]
fn import_config(
    state: State<AppState>,
    content: String,
    filename: String,
) -> Result<String, String> {
    let config_dir = state.config_dir.lock().unwrap();
    let conf_path = get_conf_path(&config_dir);

    std::fs::write(&conf_path, &content)
        .map_err(|e| format!("Failed to write config: {}", e))?;

    // Save state
    let state_data = serde_json::json!({
        "filename": filename,
        "imported_at": chrono::Local::now().to_rfc3339(),
    });
    // chrono not available — use simple timestamp
    let state_data = serde_json::json!({
        "filename": filename,
    });
    let _ = std::fs::write(
        get_state_path(&config_dir),
        serde_json::to_string_pretty(&state_data).unwrap_or_default(),
    );

    Ok(format!("Config saved: {}", filename))
}

#[tauri::command]
fn vpn_connect(state: State<AppState>) -> Result<String, String> {
    let config_dir = state.config_dir.lock().unwrap();
    let tunnel_name = state.tunnel_name.lock().unwrap();
    let conf_path = get_conf_path(&config_dir);

    if !conf_path.exists() {
        return Err("No config file loaded. Import a .conf file first.".to_string());
    }

    let wg_exe = find_wireguard_exe()
        .ok_or("WireGuard not installed. Download from https://www.wireguard.com/install/")?;

    // Check if already connected
    if let Ok(output) = Command::new("sc")
        .args(["query", &format!("WireGuardTunnel${}", tunnel_name)])
        .output()
    {
        if String::from_utf8_lossy(&output.stdout).contains("RUNNING") {
            return Ok("Already connected".to_string());
        }
    }

    // Install and start tunnel service (needs admin)
    let output = Command::new(&wg_exe)
        .args(["/installtunnelservice", &conf_path.to_string_lossy()])
        .output()
        .map_err(|e| format!("Failed to run wireguard.exe: {}", e))?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        let stdout = String::from_utf8_lossy(&output.stdout);
        return Err(format!(
            "wireguard.exe failed (exit {}): {} {}",
            output.status, stdout, stderr
        ));
    }

    Ok("Connected".to_string())
}

#[tauri::command]
fn vpn_disconnect(state: State<AppState>) -> Result<String, String> {
    let tunnel_name = state.tunnel_name.lock().unwrap();

    let wg_exe = find_wireguard_exe()
        .ok_or("WireGuard not installed")?;

    let output = Command::new(&wg_exe)
        .args(["/uninstalltunnelservice", &tunnel_name])
        .output()
        .map_err(|e| format!("Failed to run wireguard.exe: {}", e))?;

    if !output.status.success() {
        // Try force-stopping the service as fallback
        let _ = Command::new("sc")
            .args(["stop", &format!("WireGuardTunnel${}", tunnel_name)])
            .output();
        let _ = Command::new("sc")
            .args(["delete", &format!("WireGuardTunnel${}", tunnel_name)])
            .output();
    }

    Ok("Disconnected".to_string())
}

#[tauri::command]
fn read_dropped_file(path: String) -> Result<String, String> {
    std::fs::read_to_string(&path).map_err(|e| format!("Failed to read file: {}", e))
}

#[tauri::command]
fn clear_config(state: State<AppState>) -> Result<String, String> {
    let config_dir = state.config_dir.lock().unwrap();
    let _ = std::fs::remove_file(get_conf_path(&config_dir));
    let _ = std::fs::remove_file(get_state_path(&config_dir));
    Ok("Config cleared".to_string())
}

// ============================================================================
// App Setup
// ============================================================================

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let config_dir = get_config_dir();

    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_process::init())
        .manage(AppState {
            config_dir: Mutex::new(config_dir),
            tunnel_name: Mutex::new("privycs0".to_string()),
        })
        .invoke_handler(tauri::generate_handler![
            vpn_status,
            vpn_connect,
            vpn_disconnect,
            import_config,
            read_dropped_file,
            clear_config,
        ])
        .run(tauri::generate_context!())
        .unwrap_or_else(|e| {
            let msg = format!("Tauri failed to start: {}", e);
            let log_path = std::env::temp_dir().join("privycs-vpn-startup.log");
            let _ = std::fs::write(&log_path, &msg);
        });
}
