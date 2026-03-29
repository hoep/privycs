// Keep console visible on Windows so errors are not swallowed silently.
// The window_subsystem="windows" attribute hides ALL output including panics.
// We intentionally leave the console visible until the app is stable.

fn main() {
    // Write startup log to a file so we can diagnose issues
    let log_path = std::env::temp_dir().join("privycs-vpn-startup.log");
    let _ = std::fs::write(&log_path, format!("Privycs VPN starting at {:?}\n", std::time::SystemTime::now()));

    match std::panic::catch_unwind(|| {
        privycs_vpn_lib::run()
    }) {
        Ok(()) => {},
        Err(e) => {
            let msg = format!("Privycs VPN panic: {:?}", e);
            let _ = std::fs::write(&log_path, &msg);
            eprintln!("{}", msg);
        }
    }
}
