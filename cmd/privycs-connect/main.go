package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/hoep/privycs/internal/version"
)

// insecureTLS disables TLS certificate verification (for self-signed certs)
var insecureTLS bool

func main() {
	// Check for global --insecure flag before command
	args := os.Args[1:]
	for i, arg := range args {
		if arg == "--insecure" || arg == "-k" {
			insecureTLS = true
			args = append(args[:i], args[i+1:]...)
			break
		}
	}

	if len(args) < 1 {
		printUsage()
		osExit(1)
	}

	command := args[0]

	// Handle global flags that can appear as first arg
	switch command {
	case "-version", "--version", "version":
		version.PrintVersion("Connect")
		osExit(0)
	case "-help", "--help", "help":
		printUsage()
		osExit(0)
	}

	cmdArgs := args[1:]
	switch command {
	case "enroll":
		cmdEnroll(cmdArgs)
	case "up":
		cmdUp(cmdArgs)
	case "down":
		cmdDown(cmdArgs)
	case "status":
		cmdStatus(cmdArgs)
	case "unenroll":
		cmdUnenroll(cmdArgs)
	case "service":
		cmdService(cmdArgs)
	case "proxy":
		cmdProxy(cmdArgs)
	case "update":
		cmdUpdate(cmdArgs)
	case "daemon":
		cmdDaemonStart(cmdArgs)
	case "daemon-service":
		cmdDaemonService(cmdArgs)
	case "ipc":
		cmdIPC(cmdArgs)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		osExit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "privycs-connect - VPN client for Privycs networks\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect enroll <gateway-url> <token>  Enroll this device\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect up                            Connect to VPN\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect down                          Disconnect from VPN\n")
	fmt.Fprintf(os.Stderr, "  privycs-connect status                             Show connection status\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect unenroll                      Remove enrollment and config\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect service <action>              Manage systemd service\n")
	fmt.Fprintf(os.Stderr, "  privycs-connect proxy [flags]                      Run as NAT traversal proxy (advanced)\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect update                         Check for and install updates\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect daemon                         Run as background daemon (for GUI)\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect daemon-service <action>        Manage daemon system service\n")
	fmt.Fprintf(os.Stderr, "  privycs-connect ipc <json>                          Send IPC command to daemon\n")
	fmt.Fprintf(os.Stderr, "  privycs-connect version                            Show version\n")
	fmt.Fprintf(os.Stderr, "\nGlobal flags:\n")
	fmt.Fprintf(os.Stderr, "  --insecure, -k  Skip TLS certificate verification (for self-signed certs)\n")
	fmt.Fprintf(os.Stderr, "\nService actions:\n")
	fmt.Fprintf(os.Stderr, "  install   Create systemd service unit\n")
	fmt.Fprintf(os.Stderr, "  uninstall Remove systemd service unit\n")
	fmt.Fprintf(os.Stderr, "  enable    Enable auto-start on boot\n")
	fmt.Fprintf(os.Stderr, "  disable   Disable auto-start on boot\n")
	fmt.Fprintf(os.Stderr, "  start     Start the VPN service\n")
	fmt.Fprintf(os.Stderr, "  stop      Stop the VPN service\n")
	fmt.Fprintf(os.Stderr, "  status    Show service status\n")
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect enroll https://vpn.example.com a1b2c3d4e5...\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect up\n")
	fmt.Fprintf(os.Stderr, "  sudo privycs-connect service install && sudo privycs-connect service enable\n")
}

// cmdEnroll handles the "enroll" subcommand
func cmdEnroll(args []string) {
	fs := flag.NewFlagSet("enroll", flag.ExitOnError)
	verbose := fs.Bool("verbose", false, "Verbose output")
	_ = fs.Parse(args)

	remaining := fs.Args()
	if len(remaining) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: sudo privycs-connect enroll <gateway-url> <token>\n")
		fmt.Fprintf(os.Stderr, "\nExample: sudo privycs-connect enroll https://vpn.example.com a1b2c3d4e5f6...\n")
		osExit(1)
	}

	gatewayURL := remaining[0]
	token := remaining[1]
	log := NewLogger(*verbose)

	// Recommend sudo on Linux/macOS so config is written to /etc/privycs/connect/
	// and accessible when "privycs-connect up" runs with sudo later
	if !isRoot() {
		log.Warning("Running without root privileges. Config will be saved to %s", stateDir())
		log.Warning("For best results, run: sudo privycs-connect enroll %s <token>", gatewayURL)
	}

	if HasEnrollment() {
		log.Warning("Device is already enrolled. Use 'privycs-connect unenroll' first to re-enroll.")
		osExit(1)
	}

	if err := RunEnroll(gatewayURL, token, log); err != nil {
		log.Error("Enrollment failed: %v", err)
		osExit(1)
	}
}

// cmdUp handles the "up" subcommand
func cmdUp(args []string) {
	fs := flag.NewFlagSet("up", flag.ExitOnError)
	verbose := fs.Bool("verbose", false, "Verbose output")
	useProxy := fs.Bool("proxy", false, "Use NAT traversal proxy instead of direct WireGuard")
	_ = fs.Parse(args)

	log := NewLogger(*verbose)

	if !HasEnrollment() {
		log.Error("Not enrolled. Run 'privycs-connect enroll <gateway-url> <token>' first.")
		osExit(1)
	}

	state, err := LoadState()
	if err != nil {
		log.Error("Failed to load state: %v", err)
		osExit(1)
	}

	cfg, err := LoadEnrolledConfig()
	if err != nil {
		log.Error("Failed to load config: %v", err)
		osExit(1)
	}

	confPath := statePath("privycs0.conf")

	// Check if NAT traversal proxy is needed
	needsProxy := *useProxy || (cfg.NATTraversal != nil && cfg.NATTraversal.TCPTunnelHost != "")

	if needsProxy {
		log.Info("Starting with NAT traversal proxy")
		runWithProxy(cfg, state, log)
		return
	}

	// Regenerate .conf to pick up current local routes for full-tunnel preservation
	if err := WriteWireGuardConf(cfg, confPath); err != nil {
		log.Warning("Failed to regenerate WireGuard config: %v", err)
	}

	// Ensure resolvconf is available for DNS support
	ensureResolvconf(log)

	// Direct WireGuard - use wg-quick / wireguard.exe
	if err := WireGuardUp(confPath, state.InterfName, log); err != nil {
		log.Error("Failed to bring up WireGuard: %v", err)
		log.Info("Tip: Run with sudo/administrator privileges, or use 'privycs-connect up --proxy' for userspace mode")
		osExit(1)
	}

	// Update last connect time
	state.LastConnect = time.Now()
	_ = SaveState(state)

	log.Info("Connected to %s", cfg.Peer.Endpoint)
	log.Info("VPN address: %s", cfg.Interface.Address)
	if cfg.Interface.DNS != "" {
		log.Info("DNS: %s", cfg.Interface.DNS)
	}
}

// cmdDown handles the "down" subcommand
func cmdDown(args []string) {
	fs := flag.NewFlagSet("down", flag.ExitOnError)
	verbose := fs.Bool("verbose", false, "Verbose output")
	_ = fs.Parse(args)

	log := NewLogger(*verbose)

	if !HasEnrollment() {
		log.Error("Not enrolled.")
		osExit(1)
	}

	state, err := LoadState()
	if err != nil {
		log.Error("Failed to load state: %v", err)
		osExit(1)
	}

	confPath := statePath("privycs0.conf")

	if err := WireGuardDown(confPath, state.InterfName, log); err != nil {
		log.Error("Failed to bring down WireGuard: %v", err)
		osExit(1)
	}

	log.Info("Disconnected")
}

// cmdStatus handles the "status" subcommand
func cmdStatus(args []string) {
	if !HasEnrollment() {
		fmt.Println("Status: Not enrolled")
		fmt.Println("Run 'privycs-connect enroll <gateway-url> <token>' to get started.")
		return
	}

	state, err := LoadState()
	if err != nil {
		fmt.Printf("Status: Error reading state: %v\n", err)
		return
	}

	cfg, _ := LoadEnrolledConfig()

	fmt.Printf("Enrollment\n")
	fmt.Printf("  Gateway:     %s\n", state.GatewayURL)
	fmt.Printf("  Peer ID:     %d\n", state.PeerID)
	fmt.Printf("  Agent:       %s\n", state.AgentID)
	fmt.Printf("  Interface:   %s\n", state.InterfName)
	fmt.Printf("  Enrolled:    %s\n", state.EnrolledAt.Format("2006-01-02 15:04:05"))
	if !state.LastConnect.IsZero() {
		fmt.Printf("  Last Connect: %s\n", state.LastConnect.Format("2006-01-02 15:04:05"))
	}

	if cfg != nil {
		fmt.Printf("\nWireGuard Config\n")
		fmt.Printf("  Address:    %s\n", cfg.Interface.Address)
		fmt.Printf("  DNS:        %s\n", cfg.Interface.DNS)
		fmt.Printf("  Endpoint:   %s\n", cfg.Peer.Endpoint)
		fmt.Printf("  AllowedIPs: %s\n", cfg.Peer.AllowedIPs)
	}

	// Check if interface is up
	isUp, wgOutput, _ := WireGuardStatus(state.InterfName)
	if isUp {
		fmt.Printf("\nConnection: Active\n")
		// Extract key stats from wg show output
		for _, line := range strings.Split(wgOutput, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "latest handshake:") ||
				strings.HasPrefix(line, "transfer:") {
				fmt.Printf("  %s\n", line)
			}
		}
	} else {
		fmt.Printf("\nConnection: Inactive\n")
		fmt.Printf("  Run 'privycs-connect up' to connect\n")
	}

	if cfg != nil && cfg.NATTraversal != nil {
		fmt.Printf("\nNAT Traversal\n")
		if cfg.NATTraversal.STUNServer != "" {
			fmt.Printf("  STUN:       %s\n", cfg.NATTraversal.STUNServer)
		}
		if cfg.NATTraversal.TURNServer != "" {
			fmt.Printf("  TURN:       %s\n", cfg.NATTraversal.TURNServer)
		}
		if cfg.NATTraversal.TCPTunnelHost != "" {
			fmt.Printf("  TCP Tunnel: %s:%d\n", cfg.NATTraversal.TCPTunnelHost, cfg.NATTraversal.TCPTunnelPort)
		}
	}
}

// cmdUnenroll removes enrollment state and config
func cmdUnenroll(args []string) {
	fs := flag.NewFlagSet("unenroll", flag.ExitOnError)
	verbose := fs.Bool("verbose", false, "Verbose output")
	_ = fs.Parse(args)

	log := NewLogger(*verbose)

	if !HasEnrollment() {
		log.Info("Not enrolled, nothing to do.")
		return
	}

	// Try to bring down interface first
	state, _ := LoadState()
	if state != nil {
		confPath := statePath("privycs0.conf")
		_ = WireGuardDown(confPath, state.InterfName, log)
	}

	if err := ClearState(); err != nil {
		log.Error("Failed to clear state: %v", err)
		osExit(1)
	}

	log.Info("Enrollment removed. Device is no longer configured.")
}

// cmdService handles the "service" subcommand for systemd management
func cmdService(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: sudo privycs-connect service <install|uninstall|enable|disable|start|stop|status>\n")
		osExit(1)
	}

	action := args[0]
	log := NewLogger(false)

	var err error
	switch action {
	case "install":
		err = serviceInstall(log)
	case "uninstall":
		err = serviceUninstall(log)
	case "enable":
		err = serviceEnable(log)
	case "disable":
		err = serviceDisable(log)
	case "start":
		err = serviceStart(log)
	case "stop":
		err = serviceStop(log)
	case "status":
		serviceStatus(log)
		return
	default:
		fmt.Fprintf(os.Stderr, "Unknown service action: %s\n", action)
		fmt.Fprintf(os.Stderr, "Available: install, uninstall, enable, disable, start, stop, status\n")
		osExit(1)
	}

	if err != nil {
		log.Error("%v", err)
		osExit(1)
	}
}

// cmdProxy runs the legacy NAT traversal proxy mode
func cmdProxy(args []string) {
	fs := flag.NewFlagSet("proxy", flag.ExitOnError)
	configFile := fs.String("config", "", "WireGuard .conf file path")
	gatewayURL := fs.String("gateway", "", "Gateway API URL")
	token := fs.String("token", "", "API Bearer token")
	peerID := fs.String("peer", "", "WireGuard peer ID")
	localPort := fs.Int("port", 51821, "Local UDP proxy port")
	timeout := fs.Int("timeout", 5, "Connection attempt timeout in seconds")
	verbose := fs.Bool("verbose", false, "Verbose logging")
	_ = fs.Parse(args)

	if *configFile == "" && (*gatewayURL == "" || *peerID == "") {
		fmt.Fprintf(os.Stderr, "Usage: privycs-connect proxy -config peer.conf\n")
		fmt.Fprintf(os.Stderr, "   or: privycs-connect proxy -gateway <url> -token <token> -peer <id>\n")
		osExit(1)
	}

	log := NewLogger(*verbose)
	log.Info("privycs-connect %s (proxy mode)", version.GetVersionString())

	var connCfg *ConnectionConfig
	var err error

	if *configFile != "" {
		connCfg, err = LoadFromConfFile(*configFile)
		if err != nil {
			log.Error("Failed to load config file: %v", err)
			osExit(1)
		}
	}

	if *gatewayURL != "" && *peerID != "" {
		apiCfg, err := FetchFromAPI(*gatewayURL, *token, *peerID)
		switch {
		case err != nil:
			log.Error("Failed to fetch config from API: %v", err)
			if connCfg == nil {
				osExit(1)
			}
			log.Warning("Continuing with local config only")
		case connCfg == nil:
			connCfg = apiCfg
		default:
			connCfg.NATTraversal = apiCfg.NATTraversal
		}
	}

	if connCfg == nil {
		log.Error("No valid configuration loaded")
		osExit(1)
		return // osExit is a test seam (not noreturn like os.Exit); guard the deref below
	}

	connCfg.Timeout = time.Duration(*timeout) * time.Second
	runProxyMode(connCfg, *localPort, log)
}

// runWithProxy starts WireGuard with the proxy for NAT traversal
func runWithProxy(cfg *EnrolledConfig, state *ConnectState, log *Logger) {
	// Build connection config from enrolled config
	connCfg := &ConnectionConfig{
		ServerEndpoint: cfg.Peer.Endpoint,
		Timeout:        5 * time.Second,
	}

	// Extract port from endpoint
	if idx := strings.LastIndex(cfg.Peer.Endpoint, ":"); idx != -1 {
		_, _ = fmt.Sscan(cfg.Peer.Endpoint[idx+1:], &connCfg.ServerPort)
	}

	if cfg.NATTraversal != nil {
		connCfg.NATTraversal = cfg.NATTraversal
	}

	// Rewrite the .conf to point WireGuard at our local proxy
	proxyPort := 51821
	proxyCfg := *cfg
	proxyCfg.Peer.Endpoint = fmt.Sprintf("127.0.0.1:%d", proxyPort)
	proxyConfPath := statePath("privycs0-proxy.conf")
	if err := WriteWireGuardConf(&proxyCfg, proxyConfPath); err != nil {
		log.Error("Failed to write proxy config: %v", err)
		osExit(1)
	}

	// Bring up WireGuard pointing to local proxy
	if err := WireGuardUp(proxyConfPath, state.InterfName, log); err != nil {
		log.Error("Failed to bring up WireGuard: %v", err)
		osExit(1)
	}

	state.LastConnect = time.Now()
	_ = SaveState(state)

	log.Info("WireGuard up, starting NAT traversal proxy on port %d", proxyPort)

	// Run the proxy (blocks until shutdown)
	runProxyMode(connCfg, proxyPort, log)

	// Cleanup: bring down WireGuard when proxy stops
	_ = WireGuardDown(proxyConfPath, state.InterfName, log)
	_ = os.Remove(proxyConfPath)
}

// runProxyMode runs the NAT traversal proxy
func runProxyMode(connCfg *ConnectionConfig, localPort int, log *Logger) {
	proxy := NewProxy(connCfg, localPort, log)

	// cancel() is invoked explicitly on every exit path (signal goroutine,
	// proxy-failure, and normal stop) rather than via defer, because the
	// failure path calls os.Exit which would skip a deferred cancel.
	ctx, cancel := context.WithCancel(context.Background())

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info("Shutdown signal received")
		cancel()
	}()

	if err := proxy.Run(ctx); err != nil && ctx.Err() == nil {
		log.Error("Proxy failed: %v", err)
		cancel()
		osExit(1)
	}

	cancel()
	log.Info("privycs-connect stopped")
}
