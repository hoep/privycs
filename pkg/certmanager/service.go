package certmanager

import (
	"time"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// NewService creates a new certificate manager service
func NewService(config *Config) *Service {
	return &Service{
		config:             config,
		registeredServices: make(map[string]*pb.RegisteredService),
		eventStreamers:     make(map[string]chan *pb.CertificateEvent),
		metrics:            &Metrics{},
		startTime:          time.Now(),
	}
}
