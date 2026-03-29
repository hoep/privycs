// ============================================================================
// Privycs VPN Desktop Client - Tauri 2.0 Shell
// ============================================================================
// Manages window, optional system tray, and Go daemon lifecycle.
// Communicates with privycs-connect daemon via JSON IPC.

use serde::{Deserialize, Serialize};
use std::io::{BufRead, BufReader, Write};
use std::sync::Mutex;
use tauri::{Manager, State};

// ============================================================================
// IPC Types — mirror the Go daemon's JSON protocol
// ============================================================================

#[derive(Debug, Serialize, Deserialize, Clone)]
struct IPCRequest {
    command: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    params: Option<serde_json::Value>,
}

#[derive(Debug, Serialize, Deserialize, Clone)]
struct IPCResponse {
    success: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    data: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<String>,
}

// ============================================================================
// Daemon Connection State
// ============================================================================

struct DaemonConnection {
    socket_path: String,
}

impl DaemonConnection {
    fn new() -> Self {
        #[cfg(unix)]
        let socket_path = "/var/run/privycs-connect.sock".to_string();
        #[cfg(windows)]
        let socket_path = "127.0.0.1:51820".to_string();

        DaemonConnection { socket_path }
    }

    fn send_command(&self, req: &IPCRequest) -> Result<IPCResponse, String> {
        #[cfg(unix)]
        let stream = std::os::unix::net::UnixStream::connect(&self.socket_path)
            .map_err(|e| format!("Failed to connect to daemon: {}", e))?;

        #[cfg(windows)]
        let stream = std::net::TcpStream::connect(&self.socket_path)
            .map_err(|e| format!("Failed to connect to daemon: {}", e))?;

        let mut writer = stream
            .try_clone()
            .map_err(|e| format!("Clone failed: {}", e))?;

        let json = serde_json::to_string(req).map_err(|e| format!("Serialize failed: {}", e))?;
        writer
            .write_all(json.as_bytes())
            .map_err(|e| format!("Write failed: {}", e))?;
        writer
            .write_all(b"\n")
            .map_err(|e| format!("Write newline failed: {}", e))?;
        writer
            .flush()
            .map_err(|e| format!("Flush failed: {}", e))?;

        let reader = BufReader::new(stream);
        let mut line = String::new();
        let mut buf_reader = reader;
        buf_reader
            .read_line(&mut line)
            .map_err(|e| format!("Read failed: {}", e))?;

        serde_json::from_str(&line).map_err(|e| format!("Parse failed: {}", e))
    }
}

struct AppState {
    daemon: Mutex<DaemonConnection>,
}

// ============================================================================
// Tauri Commands — called from Vue frontend via invoke()
// ============================================================================

#[tauri::command]
fn daemon_status(state: State<AppState>) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "status".to_string(),
        params: None,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Unknown error".to_string()))
    }
}

#[tauri::command]
fn vpn_connect(
    state: State<AppState>,
    protocol: Option<String>,
) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let params = protocol.map(|p| serde_json::json!({"protocol": p}));
    let req = IPCRequest {
        command: "connect".to_string(),
        params,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Connect failed".to_string()))
    }
}

#[tauri::command]
fn vpn_disconnect(state: State<AppState>) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "disconnect".to_string(),
        params: None,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Disconnect failed".to_string()))
    }
}

#[tauri::command]
fn set_protocol(state: State<AppState>, protocol: String) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "set_protocol".to_string(),
        params: Some(serde_json::json!({"protocol": protocol})),
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Failed to set protocol".to_string()))
    }
}

#[tauri::command]
fn enroll(
    state: State<AppState>,
    gateway_url: String,
    token: String,
) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "enroll".to_string(),
        params: Some(serde_json::json!({
            "gateway_url": gateway_url,
            "token": token
        })),
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Enrollment failed".to_string()))
    }
}

#[tauri::command]
fn unenroll(state: State<AppState>) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "unenroll".to_string(),
        params: None,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Unenroll failed".to_string()))
    }
}

#[tauri::command]
fn set_kill_switch(state: State<AppState>, enabled: bool) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "kill_switch".to_string(),
        params: Some(serde_json::json!({"enabled": enabled})),
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Failed".to_string()))
    }
}

#[tauri::command]
fn set_auto_connect(
    state: State<AppState>,
    config: serde_json::Value,
) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "auto_connect".to_string(),
        params: Some(config),
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Failed".to_string()))
    }
}

#[tauri::command]
fn import_config(
    state: State<AppState>,
    protocol: String,
    content: String,
    filename: String,
) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "import_config".to_string(),
        params: Some(serde_json::json!({
            "protocol": protocol,
            "content": content,
            "filename": filename
        })),
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Import failed".to_string()))
    }
}

#[tauri::command]
fn read_dropped_file(path: String) -> Result<String, String> {
    std::fs::read_to_string(&path).map_err(|e| format!("Failed to read file: {}", e))
}

#[tauri::command]
fn get_logs(state: State<AppState>) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "logs".to_string(),
        params: None,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Failed to get logs".to_string()))
    }
}

#[tauri::command]
fn get_gateways(state: State<AppState>) -> Result<serde_json::Value, String> {
    let daemon = state.daemon.lock().map_err(|e| e.to_string())?;
    let req = IPCRequest {
        command: "gateways".to_string(),
        params: None,
    };
    let resp = daemon.send_command(&req)?;
    if resp.success {
        Ok(resp.data.unwrap_or(serde_json::Value::Null))
    } else {
        Err(resp.error.unwrap_or_else(|| "Failed to get gateways".to_string()))
    }
}

// ============================================================================
// App Setup
// ============================================================================

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_notification::init())
        .plugin(tauri_plugin_process::init())
        .manage(AppState {
            daemon: Mutex::new(DaemonConnection::new()),
        })
        .invoke_handler(tauri::generate_handler![
            daemon_status,
            vpn_connect,
            vpn_disconnect,
            set_protocol,
            enroll,
            unenroll,
            set_kill_switch,
            set_auto_connect,
            import_config,
            read_dropped_file,
            get_logs,
            get_gateways,
        ])
        .run(tauri::generate_context!())
        .unwrap_or_else(|e| {
            let msg = format!("Tauri failed to start: {}", e);
            let log_path = std::env::temp_dir().join("privycs-vpn-startup.log");
            let _ = std::fs::write(&log_path, &msg);
            eprintln!("{}", msg);
        });
}
