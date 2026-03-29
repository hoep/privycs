// Hide console window on Windows in release builds
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

fn main() {
    // Write startup log to a file for diagnostics
    let log_path = std::env::temp_dir().join("privycs-vpn-startup.log");
    let _ = std::fs::write(&log_path, format!("Privycs VPN starting at {:?}\n", std::time::SystemTime::now()));

    match std::panic::catch_unwind(|| {
        privycs_vpn_lib::run()
    }) {
        Ok(()) => {},
        Err(e) => {
            let msg = format!("Privycs VPN panic: {:?}", e);
            let _ = std::fs::write(&log_path, &msg);
        }
    }
}
