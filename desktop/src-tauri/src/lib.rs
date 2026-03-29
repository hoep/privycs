// ============================================================================
// Privycs VPN Desktop Client - Tauri 2.0 Shell
// ============================================================================
// Manages system tray, autostart, and Go daemon lifecycle.
// Communicates with privycs-connect daemon via JSON IPC.

use serde::{Deserialize, Serialize};
use std::io::{BufRead, BufReader, Write};
use std::sync::Mutex;
use tauri::{
    menu::{Menu, MenuItem},
    tray::TrayIconBuilder,
    Emitter, Manager, State,
};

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
        .plugin(tauri_plugin_autostart::init(
            tauri_plugin_autostart::MacosLauncher::LaunchAgent,
            Some(vec!["--hidden"]),
        ))
        .plugin(tauri_plugin_notification::init())
        .plugin(tauri_plugin_process::init())
        .manage(AppState {
            daemon: Mutex::new(DaemonConnection::new()),
        })
        .setup(|app| {
            // Create system tray
            let quit = MenuItem::with_id(app, "quit", "Quit Privycs VPN", true, None::<&str>)?;
            let show = MenuItem::with_id(app, "show", "Show Window", true, None::<&str>)?;
            let connect = MenuItem::with_id(app, "connect", "Connect", true, None::<&str>)?;
            let disconnect =
                MenuItem::with_id(app, "disconnect", "Disconnect", true, None::<&str>)?;

            let menu = Menu::with_items(app, &[&show, &connect, &disconnect, &quit])?;

            let _tray = TrayIconBuilder::new()
                .menu(&menu)
                .tooltip("Privycs VPN - Disconnected")
                .on_menu_event(move |app, event| match event.id().as_ref() {
                    "quit" => {
                        app.exit(0);
                    }
                    "show" => {
                        if let Some(window) = app.get_webview_window("main") {
                            let _ = window.show();
                            let _ = window.set_focus();
                        }
                    }
                    "connect" => {
                        // Trigger connect via frontend event
                        if let Some(window) = app.get_webview_window("main") {
                            let _ = window.emit("tray-connect", ());
                        }
                    }
                    "disconnect" => {
                        if let Some(window) = app.get_webview_window("main") {
                            let _ = window.emit("tray-disconnect", ());
                        }
                    }
                    _ => {}
                })
                .build(app)?;

            Ok(())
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
            get_logs,
            get_gateways,
        ])
        .run(tauri::generate_context!())
        .expect("error while running Privycs VPN");
}
