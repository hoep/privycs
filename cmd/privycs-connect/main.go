package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoep/privycs/internal/version"
)

func main() {
	// CLI flags
	configFile := flag.String("config", "", "WireGuard .conf file path")
	gatewayURL := flag.String("gateway", "", "Gateway API URL (e.g. https://app.privycs.com)")
	token := flag.String("token", "", "API Bearer token for authentication")
	peerID := flag.String("peer", "", "WireGuard peer ID (fetches config from API)")
	localPort := flag.Int("port", 51821, "Local UDP proxy port")
	timeout := flag.Int("timeout", 5, "Connection attempt timeout in seconds")
	verbose := flag.Bool("verbose", false, "Verbose logging")
	showVersion := flag.Bool("version", false, "Show version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "privycs-connect - NAT Traversal proxy for WireGuard\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect -config peer.conf\n")
		fmt.Fprintf(os.Stderr, "  privycs-connect -gateway https://app.privycs.com -token <token> -peer 3930\n\n")
		fmt.Fprintf(os.Stderr, "The proxy sits between WireGuard and the network, providing a fallback chain:\n")
		fmt.Fprintf(os.Stderr, "  1. Direct UDP  (standard connection)\n")
		fmt.Fprintf(os.Stderr, "  2. STUN        (NAT hole-punching)\n")
		fmt.Fprintf(os.Stderr, "  3. TURN Relay  (gateway relays traffic)\n")
		fmt.Fprintf(os.Stderr, "  4. TCP Tunnel  (UDP-over-TCP for strict firewalls)\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *showVersion {
		version.PrintVersion("Connect")
		os.Exit(0)
	}

	// Validate inputs
	if *configFile == "" && (*gatewayURL == "" || *peerID == "") {
		fmt.Fprintf(os.Stderr, "Error: provide either -config <file> or -gateway <url> -peer <id>\n\n")
		flag.Usage()
		os.Exit(1)
	}

	log := NewLogger(*verbose)

	log.Info("privycs-connect %s starting", version.GetVersionString())

	// Load connection configuration
	var connCfg *ConnectionConfig
	var err error

	if *configFile != "" {
		// Parse from .conf file + embedded NAT traversal hints
		connCfg, err = LoadFromConfFile(*configFile)
		if err != nil {
			log.Error("Failed to load config file: %v", err)
			os.Exit(1)
		}
	}

	if *gatewayURL != "" && *peerID != "" {
		// Fetch from API (overrides or supplements .conf file)
		apiCfg, err := FetchFromAPI(*gatewayURL, *token, *peerID)
		if err != nil {
			log.Error("Failed to fetch config from API: %v", err)
			if connCfg == nil {
				os.Exit(1)
			}
			log.Warning("Continuing with local config only")
		} else if connCfg == nil {
			connCfg = apiCfg
		} else {
			// Merge API NAT traversal info into local config
			connCfg.NATTraversal = apiCfg.NATTraversal
		}
	}

	if connCfg == nil {
		log.Error("No valid configuration loaded")
		os.Exit(1)
	}

	connCfg.Timeout = time.Duration(*timeout) * time.Second

	log.Info("Target endpoint: %s", connCfg.ServerEndpoint)
	if connCfg.NATTraversal != nil {
		if connCfg.NATTraversal.STUNServer != "" {
			log.Info("STUN server: %s", connCfg.NATTraversal.STUNServer)
		}
		if connCfg.NATTraversal.TURNServer != "" {
			log.Info("TURN server: %s (credential expires %s)",
				connCfg.NATTraversal.TURNServer,
				time.Unix(connCfg.NATTraversal.ExpiresAt, 0).Format("2006-01-02 15:04"))
		}
		if connCfg.NATTraversal.TCPTunnelHost != "" {
			log.Info("TCP tunnel: %s:%d", connCfg.NATTraversal.TCPTunnelHost, connCfg.NATTraversal.TCPTunnelPort)
		}
	}

	// Create and start the proxy
	proxy := NewProxy(connCfg, *localPort, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info("Shutdown signal received")
		cancel()
	}()

	if err := proxy.Run(ctx); err != nil && ctx.Err() == nil {
		log.Error("Proxy failed: %v", err)
		os.Exit(1)
	}

	log.Info("privycs-connect stopped")
}
