package certmanager

import (
	"fmt"
	"time"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// WatchCertificateEvents streams certificate events
func (s *Service) WatchCertificateEvents(req *pb.WatchEventsRequest, stream pb.CertificateManager_WatchCertificateEventsServer) error {
	eventChan := make(chan *pb.CertificateEvent, 100)
	streamID := fmt.Sprintf("stream-%d", time.Now().UnixNano())

	s.streamersMutex.Lock()
	s.eventStreamers[streamID] = eventChan
	s.streamersMutex.Unlock()

	defer func() {
		s.streamersMutex.Lock()
		delete(s.eventStreamers, streamID)
		s.streamersMutex.Unlock()
		close(eventChan)
	}()

	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return nil
			}

			// Filter events if needed
			if len(req.EventTypes) > 0 && !contains(req.EventTypes, event.Type) {
				continue
			}

			if req.DomainFilter != "" && event.Domain != req.DomainFilter {
				continue
			}

			if err := stream.Send(event); err != nil {
				return err
			}

		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}

// broadcastEvent broadcasts event to all streamers
func (s *Service) broadcastEvent(event *pb.CertificateEvent) {
	s.streamersMutex.RLock()
	defer s.streamersMutex.RUnlock()

	for _, eventChan := range s.eventStreamers {
		select {
		case eventChan <- event:
		default:
			// Channel is full, skip this event for this stream
		}
	}
}
