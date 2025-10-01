package certmanager

import (
	"sync"
	"time"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// Service implements the Certificate Manager gRPC service
type Service struct {
	pb.UnimplementedCertificateManagerServer

	config             *Config
	registeredServices map[string]*pb.RegisteredService
	servicesMutex      sync.RWMutex
	eventStreamers     map[string]chan *pb.CertificateEvent
	streamersMutex     sync.RWMutex
	metrics            *Metrics
	startTime          time.Time
}

// Config contains certificate manager configuration
type Config struct {
	Domain                string
	Email                 string
	DNSProvider           pb.DNSProvider
	SSLDirectory          string
	BackupDirectory       string
	RenewalWarningDays    int32
	RenewalCriticalDays   int32
	AutoRenewalEnabled    bool
	AutoDeploymentEnabled bool
	NotificationWebhooks  []string
	DNSConfiguration      map[string]string
}

// Metrics tracks service metrics
type Metrics struct {
	CertificatesManaged int32
	ServicesRegistered  int32
	RenewalsLast24h     int32
	DeploymentsLast24h  int32
	FailedOperations    int32
	AverageRenewalTime  float64
	mutex               sync.RWMutex
}
