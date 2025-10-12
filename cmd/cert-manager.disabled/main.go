package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/hoep/privycs/pkg/certmanager"
	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// Configuration flags
var (
	port                 = flag.Int("port", 9443, "gRPC server port")
	domain               = flag.String("domain", getEnv("PRIVYCS_DOMAIN", "privycs.com"), "Domain name")
	email                = flag.String("email", getEnv("PRIVYCS_EMAIL", "admin@privycs.com"), "Email for Let's Encrypt")
	dnsProvider          = flag.String("dns-provider", getEnv("DNS_PROVIDER", "cloudflare"), "DNS provider")
	sslDir               = flag.String("ssl-dir", getEnv("SSL_DIR", "/home/privycs/projects/privycs/ssl"), "SSL directory")
	backupDir            = flag.String("backup-dir", getEnv("BACKUP_DIR", "/home/privycs/projects/privycs/ssl/backup"), "Backup directory")
	warningDays          = flag.Int("warning-days", getEnvInt("CERT_WARNING_DAYS", 14), "Certificate warning threshold in days")
	criticalDays         = flag.Int("critical-days", getEnvInt("CERT_CRITICAL_DAYS", 7), "Certificate critical threshold in days")
	autoRenewal          = flag.Bool("auto-renewal", getEnvBool("AUTO_RENEWAL", true), "Enable automatic renewal")
	autoDeployment       = flag.Bool("auto-deployment", getEnvBool("AUTO_DEPLOYMENT", true), "Enable automatic deployment")
	notificationWebhooks = flag.String("webhooks", getEnv("WEBHOOK_URL", ""), "Notification webhook URLs (comma-separated)")
	logLevel             = flag.String("log-level", getEnv("LOG_LEVEL", "info"), "Log level (debug, info, warn, error)")
)

func main() {
	flag.Parse()

	// Setup logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("Starting Privycs Certificate Manager v1.0.0")
	log.Printf("Domain: %s, Port: %d, SSL Dir: %s", *domain, *port, *sslDir)

	// Parse DNS provider
	dnsProviderEnum := parseDNSProvider(*dnsProvider)

	// Parse webhook URLs
	var webhooks []string
	if *notificationWebhooks != "" {
		webhooks = strings.Split(*notificationWebhooks, ",")
		for i, webhook := range webhooks {
			webhooks[i] = strings.TrimSpace(webhook)
		}
	}

	// Create service configuration
	config := &certmanager.Config{
		Domain:                *domain,
		Email:                 *email,
		DNSProvider:           dnsProviderEnum,
		SSLDirectory:          *sslDir,
		BackupDirectory:       *backupDir,
		RenewalWarningDays:    int32(*warningDays),
		RenewalCriticalDays:   int32(*criticalDays),
		AutoRenewalEnabled:    *autoRenewal,
		AutoDeploymentEnabled: *autoDeployment,
		NotificationWebhooks:  webhooks,
		DNSConfiguration:      loadDNSConfiguration(),
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Create certificate manager service
	certService := certmanager.NewService(config)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(16*1024*1024), // 16MB
		grpc.MaxSendMsgSize(16*1024*1024), // 16MB
	)

	// Register services
	pb.RegisterCertificateManagerServer(grpcServer, certService)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", *port, err)
	}

	// Start background tasks
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start certificate monitoring
	go startCertificateMonitoring(ctx, certService)

	// Start auto-renewal if enabled
	if config.AutoRenewalEnabled {
		go startAutoRenewal(ctx, certService)
	}

	log.Printf("Certificate Manager gRPC server listening on port %d", *port)
	log.Printf("Auto-renewal: %v, Auto-deployment: %v", config.AutoRenewalEnabled, config.AutoDeploymentEnabled)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// Wait for shutdown signal
	sig := <-sigChan
	log.Printf("Received signal: %v", sig)
	log.Println("Shutting down Certificate Manager...")

	// Graceful shutdown
	grpcServer.GracefulStop()
	log.Println("Certificate Manager stopped")
}

// parseDNSProvider converts string to DNS provider enum
func parseDNSProvider(provider string) pb.DNSProvider {
	switch strings.ToLower(provider) {
	case "cloudflare":
		return pb.DNSProvider_DNS_CLOUDFLARE
	case "route53":
		return pb.DNSProvider_DNS_ROUTE53
	case "digitalocean":
		return pb.DNSProvider_DNS_DIGITALOCEAN
	case "manual":
		return pb.DNSProvider_DNS_MANUAL
	default:
		log.Printf("Unknown DNS provider: %s, defaulting to cloudflare", provider)
		return pb.DNSProvider_DNS_CLOUDFLARE
	}
}

// loadDNSConfiguration loads DNS provider specific configuration
func loadDNSConfiguration() map[string]string {
	config := make(map[string]string)

	// Cloudflare configuration
	if token := getEnv("CLOUDFLARE_API_TOKEN", ""); token != "" {
		config["cloudflare_api_token"] = token
	}

	// Route53 configuration
	if accessKey := getEnv("AWS_ACCESS_KEY_ID", ""); accessKey != "" {
		config["aws_access_key_id"] = accessKey
	}
	if secretKey := getEnv("AWS_SECRET_ACCESS_KEY", ""); secretKey != "" {
		config["aws_secret_access_key"] = secretKey
	}
	if region := getEnv("AWS_DEFAULT_REGION", ""); region != "" {
		config["aws_region"] = region
	}

	// DigitalOcean configuration
	if token := getEnv("DIGITALOCEAN_TOKEN", ""); token != "" {
		config["digitalocean_token"] = token
	}

	return config
}

// validateConfig validates the service configuration
func validateConfig(config *certmanager.Config) error {
	if config.Domain == "" {
		return fmt.Errorf("domain is required")
	}

	if config.Email == "" {
		return fmt.Errorf("email is required")
	}

	// Validate SSL directory
	// SSL directory for certificates - owner + group access
	if err := os.MkdirAll(config.SSLDirectory, 0750); err != nil {
		return fmt.Errorf("failed to create SSL directory %s: %v", config.SSLDirectory, err)
	}

	// Validate backup directory
	// Backup directory - owner + group access
	if err := os.MkdirAll(config.BackupDirectory, 0750); err != nil {
		return fmt.Errorf("failed to create backup directory %s: %v", config.BackupDirectory, err)
	}

	// Validate thresholds
	if config.RenewalCriticalDays >= config.RenewalWarningDays {
		return fmt.Errorf("critical days (%d) must be less than warning days (%d)",
			config.RenewalCriticalDays, config.RenewalWarningDays)
	}

	return nil
}

// startCertificateMonitoring starts background certificate monitoring
func startCertificateMonitoring(ctx context.Context, service *certmanager.Service) {
	ticker := time.NewTicker(1 * time.Hour) // Check every hour
	defer ticker.Stop()

	log.Println("Starting certificate monitoring...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Certificate monitoring stopped")
			return

		case <-ticker.C:
			// Check certificate status
			status, err := service.GetCertificateStatus(ctx, &pb.GetCertificateStatusRequest{})
			if err != nil {
				log.Printf("Certificate monitoring error: %v", err)
				continue
			}

			// Log certificate status
			log.Printf("Certificate monitoring: domain=%s, valid=%v, expires_in=%d days",
				status.Domain, status.IsValid, status.DaysUntilExpiry)

			// Check if certificate needs attention
			if !status.IsValid {
				log.Printf("WARNING: Certificate for %s is not valid!", status.Domain)
			} else if status.DaysUntilExpiry <= 7 {
				log.Printf("CRITICAL: Certificate for %s expires in %d days!", status.Domain, status.DaysUntilExpiry)
			} else if status.DaysUntilExpiry <= 14 {
				log.Printf("WARNING: Certificate for %s expires in %d days", status.Domain, status.DaysUntilExpiry)
			}
		}
	}
}

// startAutoRenewal starts automatic certificate renewal
func startAutoRenewal(ctx context.Context, service *certmanager.Service) {
	// Check every 12 hours
	ticker := time.NewTicker(12 * time.Hour)
	defer ticker.Stop()

	log.Println("Starting auto-renewal monitoring...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Auto-renewal monitoring stopped")
			return

		case <-ticker.C:
			// Check if renewal is needed
			status, err := service.GetCertificateStatus(ctx, &pb.GetCertificateStatusRequest{})
			if err != nil {
				log.Printf("Auto-renewal check error: %v", err)
				continue
			}

			// Renew if certificate expires within 30 days
			if status.DaysUntilExpiry <= 30 {
				log.Printf("Auto-renewal triggered: certificate expires in %d days", status.DaysUntilExpiry)

				renewReq := &pb.RenewCertificateRequest{
					Domain:       status.Domain,
					ForceRenewal: false,
					DryRun:       false,
				}

				renewResp, err := service.RenewCertificate(ctx, renewReq)
				if err != nil {
					log.Printf("Auto-renewal failed: %v", err)
				} else if renewResp.Success {
					log.Printf("Auto-renewal completed successfully")

					// Auto-deploy if enabled
					if config, _ := service.GetConfig(ctx, &pb.Empty{}); config != nil && config.AutoDeploymentEnabled {
						deployReq := &pb.DeployCertificateRequest{
							Domain:       status.Domain,
							HotReload:    true,
							CreateBackup: true,
						}

						deployResp, err := service.DeployCertificate(ctx, deployReq)
						if err != nil {
							log.Printf("Auto-deployment failed: %v", err)
						} else if deployResp.Success {
							log.Printf("Auto-deployment completed successfully")
						}
					}
				} else {
					log.Printf("Auto-renewal failed: %s", renewResp.Message)
				}
			}
		}
	}
}

// Utility functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
