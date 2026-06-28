package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"runtime"
)

// cmdDaemonStart handles the "daemon" subcommand
func cmdDaemonStart(args []string) {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	verbose := fs.Bool("verbose", false, "Verbose output")
	_ = fs.Parse(args)

	log := NewLogger(*verbose)

	if !isRoot() {
		log.Error("Daemon must run as root (use sudo)")
		os.Exit(1)
	}

	if err := RunDaemon(log); err != nil {
		log.Error("Daemon failed: %v", err)
		os.Exit(1)
	}
}

// cmdDaemonService manages the daemon system service (install/uninstall/start/stop)
func cmdDaemonService(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: sudo privycs-connect daemon-service <install|uninstall|start|stop|status>\n")
		fmt.Fprintf(os.Stderr, "\nActions:\n")
		fmt.Fprintf(os.Stderr, "  install   Install daemon as system service (auto-starts on boot)\n")
		fmt.Fprintf(os.Stderr, "  uninstall Remove daemon system service\n")
		fmt.Fprintf(os.Stderr, "  start     Start the daemon service\n")
		fmt.Fprintf(os.Stderr, "  stop      Stop the daemon service\n")
		fmt.Fprintf(os.Stderr, "  status    Check if daemon service is running\n")
		os.Exit(1)
	}

	log := NewLogger(false)
	action := args[0]

	var err error
	switch action {
	case "install":
		err = daemonServiceInstall(log)
		if err == nil {
			// Auto-start after install
			_ = daemonServiceStart(log)
		}
	case "uninstall":
		err = daemonServiceUninstall(log)
	case "start":
		err = daemonServiceStart(log)
	case "stop":
		err = daemonServiceStop(log)
	case "status":
		if daemonServiceStatus(log) {
			fmt.Println("Daemon service: running")
		} else {
			fmt.Println("Daemon service: not running")
		}
		return
	default:
		fmt.Fprintf(os.Stderr, "Unknown action: %s\n", action)
		os.Exit(1)
	}

	if err != nil {
		log.Error("%v", err)
		os.Exit(1)
	}
}

// cmdIPC sends a command to the running daemon via IPC
func cmdIPC(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: privycs-connect ipc <command> [json-params]\n")
		fmt.Fprintf(os.Stderr, "\nCommands: status, connect, disconnect, set_protocol, enroll, unenroll,\n")
		fmt.Fprintf(os.Stderr, "          kill_switch, auto_connect, logs, gateways\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect ipc status\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect ipc connect '{\"protocol\":\"wireguard\"}'\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect ipc set_protocol '{\"protocol\":\"openvpn\"}'\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect ipc enroll '{\"gateway_url\":\"https://vpn.example.com\",\"token\":\"abc123\"}'\n")
		os.Exit(1)
	}

	command := args[0]
	var params json.RawMessage
	if len(args) > 1 {
		params = json.RawMessage(args[1])
	}

	req := IPCRequest{
		Command: command,
		Params:  params,
	}

	// Connect to daemon
	conn, err := connectToDaemon()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to daemon: %v\n", err)
		fmt.Fprintf(os.Stderr, "Is the daemon running? Start with: sudo privycs-connect daemon\n")
		os.Exit(1)
	}
	// conn is closed explicitly on every exit path below instead of via defer,
	// because the error paths call os.Exit (which would skip a deferred Close).

	// Send request
	encoder := json.NewEncoder(conn)
	if err := encoder.Encode(req); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to send command: %v\n", err)
		_ = conn.Close()
		os.Exit(1)
	}

	// Read response
	var resp IPCResponse
	decoder := json.NewDecoder(conn)
	if err := decoder.Decode(&resp); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read response: %v\n", err)
		_ = conn.Close()
		os.Exit(1)
	}

	// Pretty-print response
	output, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println(string(output))

	if !resp.Success {
		_ = conn.Close()
		os.Exit(1)
	}
	_ = conn.Close()
}

// connectToDaemon establishes a connection to the running daemon
func connectToDaemon() (net.Conn, error) {
	if runtime.GOOS == "windows" {
		return net.Dial("tcp", "127.0.0.1:51820")
	}
	return net.Dial("unix", unixSocketPath)
}
