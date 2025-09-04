package grpc

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	workerpb "github.com/hoep/privycs/pkg/proto/worker/v1"
)

// WorkerServerMinimal implements the WorkerService gRPC interface with minimal functionality
type WorkerServerMinimal struct {
	workerpb.UnimplementedWorkerServiceServer
	logger       *log.Logger
	healthServer *health.Server
}

// NewWorkerServerMinimal creates a new minimal worker service gRPC server
func NewWorkerServerMinimal() *WorkerServerMinimal {
	return &WorkerServerMinimal{
		logger:       log.New(log.Writer(), "[WORKER-GRPC] ", log.LstdFlags|log.Lshortfile),
		healthServer: health.NewServer(),
	}
}

// Start starts the gRPC server
func (s *WorkerServerMinimal) Start(port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	grpcServer := grpc.NewServer()
	workerpb.RegisterWorkerServiceServer(grpcServer, s)
	grpc_health_v1.RegisterHealthServer(grpcServer, s.healthServer)
	reflection.Register(grpcServer)

	s.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	s.logger.Printf("Worker gRPC server starting on port %d", port)

	return grpcServer.Serve(lis)
}

// Job Management Methods

func (s *WorkerServerMinimal) CreateJob(ctx context.Context, req *workerpb.CreateJobRequest) (*workerpb.CreateJobResponse, error) {
	s.logger.Printf("CreateJob request received")

	job := &workerpb.Job{
		Id:        fmt.Sprintf("job_%d", time.Now().UnixNano()),
		Status:    workerpb.JobStatus_JOB_STATUS_PENDING,
		Priority:  1,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
	}

	return &workerpb.CreateJobResponse{
		Metadata: s.createResponseMetadata(ctx),
		Job:      job,
	}, nil
}

func (s *WorkerServerMinimal) GetJob(ctx context.Context, req *workerpb.GetJobRequest) (*workerpb.GetJobResponse, error) {
	s.logger.Printf("GetJob request received: %s", req.JobId)

	job := &workerpb.Job{
		Id:        req.JobId,
		Status:    workerpb.JobStatus_JOB_STATUS_RUNNING,
		Priority:  1,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
	}

	return &workerpb.GetJobResponse{
		Metadata: s.createResponseMetadata(ctx),
		Job:      job,
	}, nil
}

func (s *WorkerServerMinimal) UpdateJob(ctx context.Context, req *workerpb.UpdateJobRequest) (*workerpb.UpdateJobResponse, error) {
	s.logger.Printf("UpdateJob request received")

	job := &workerpb.Job{
		Id:        "updated-job",
		Status:    workerpb.JobStatus_JOB_STATUS_RUNNING,
		Priority:  1,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
	}

	return &workerpb.UpdateJobResponse{
		Metadata: s.createResponseMetadata(ctx),
		Job:      job,
	}, nil
}

func (s *WorkerServerMinimal) CancelJob(ctx context.Context, req *workerpb.CancelJobRequest) (*emptypb.Empty, error) {
	s.logger.Printf("CancelJob request received: %s", req.JobId)
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) RetryJob(ctx context.Context, req *workerpb.RetryJobRequest) (*workerpb.RetryJobResponse, error) {
	s.logger.Printf("RetryJob request received: %s", req.JobId)

	return &workerpb.RetryJobResponse{
		Metadata: s.createResponseMetadata(ctx),
	}, nil
}

func (s *WorkerServerMinimal) ListJobs(ctx context.Context, req *workerpb.ListJobsRequest) (*workerpb.ListJobsResponse, error) {
	s.logger.Printf("ListJobs request received")

	jobs := []*workerpb.Job{
		{
			Id:        "job_001",
			Status:    workerpb.JobStatus_JOB_STATUS_COMPLETED,
			Priority:  1,
			CreatedAt: timestamppb.Now(),
			UpdatedAt: timestamppb.Now(),
		},
	}

	return &workerpb.ListJobsResponse{
		Metadata: s.createResponseMetadata(ctx),
		Jobs:     jobs,
	}, nil
}

func (s *WorkerServerMinimal) GetJobResult(ctx context.Context, req *workerpb.GetJobResultRequest) (*workerpb.GetJobResultResponse, error) {
	s.logger.Printf("GetJobResult request received: %s", req.JobId)

	return &workerpb.GetJobResultResponse{
		Metadata: s.createResponseMetadata(ctx),
	}, nil
}

// Queue Management Methods

func (s *WorkerServerMinimal) CreateQueue(ctx context.Context, req *workerpb.CreateQueueRequest) (*workerpb.CreateQueueResponse, error) {
	s.logger.Printf("CreateQueue request received")

	return &workerpb.CreateQueueResponse{
		Metadata: s.createResponseMetadata(ctx),
	}, nil
}

func (s *WorkerServerMinimal) GetQueue(ctx context.Context, req *workerpb.GetQueueRequest) (*workerpb.GetQueueResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetQueue not implemented")
}

func (s *WorkerServerMinimal) UpdateQueue(ctx context.Context, req *workerpb.UpdateQueueRequest) (*workerpb.UpdateQueueResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateQueue not implemented")
}

func (s *WorkerServerMinimal) DeleteQueue(ctx context.Context, req *workerpb.DeleteQueueRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) ListQueues(ctx context.Context, req *workerpb.ListQueuesRequest) (*workerpb.ListQueuesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListQueues not implemented")
}

func (s *WorkerServerMinimal) PauseQueue(ctx context.Context, req *workerpb.PauseQueueRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) ResumeQueue(ctx context.Context, req *workerpb.ResumeQueueRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) DrainQueue(ctx context.Context, req *workerpb.DrainQueueRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) GetQueueStats(ctx context.Context, req *workerpb.GetQueueStatsRequest) (*workerpb.GetQueueStatsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetQueueStats not implemented")
}

// Schedule Management Methods

func (s *WorkerServerMinimal) CreateSchedule(ctx context.Context, req *workerpb.CreateScheduleRequest) (*workerpb.CreateScheduleResponse, error) {
	s.logger.Printf("CreateSchedule request received")

	return &workerpb.CreateScheduleResponse{
		Metadata: s.createResponseMetadata(ctx),
	}, nil
}

func (s *WorkerServerMinimal) GetSchedule(ctx context.Context, req *workerpb.GetScheduleRequest) (*workerpb.GetScheduleResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetSchedule not implemented")
}

func (s *WorkerServerMinimal) UpdateSchedule(ctx context.Context, req *workerpb.UpdateScheduleRequest) (*workerpb.UpdateScheduleResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateSchedule not implemented")
}

func (s *WorkerServerMinimal) DeleteSchedule(ctx context.Context, req *workerpb.DeleteScheduleRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) ListSchedules(ctx context.Context, req *workerpb.ListSchedulesRequest) (*workerpb.ListSchedulesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListSchedules not implemented")
}

func (s *WorkerServerMinimal) PauseSchedule(ctx context.Context, req *workerpb.PauseScheduleRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) ResumeSchedule(ctx context.Context, req *workerpb.ResumeScheduleRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// Worker Operations

func (s *WorkerServerMinimal) RegisterWorker(ctx context.Context, req *workerpb.RegisterWorkerRequest) (*workerpb.RegisterWorkerResponse, error) {
	return nil, status.Error(codes.Unimplemented, "RegisterWorker not implemented")
}

func (s *WorkerServerMinimal) WorkerHeartbeat(ctx context.Context, req *workerpb.WorkerHeartbeatRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) GetNextJob(ctx context.Context, req *workerpb.GetNextJobRequest) (*workerpb.GetNextJobResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetNextJob not implemented")
}

func (s *WorkerServerMinimal) ReportJobProgress(ctx context.Context, req *workerpb.ReportJobProgressRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) CompleteJob(ctx context.Context, req *workerpb.CompleteJobRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *WorkerServerMinimal) FailJob(ctx context.Context, req *workerpb.FailJobRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// Health Check Implementation
func (s *WorkerServerMinimal) HealthCheck(ctx context.Context, req *commonpb.HealthCheckRequest) (*commonpb.HealthCheckResponse, error) {
	s.logger.Printf("HealthCheck request received")

	return &commonpb.HealthCheckResponse{
		Status: commonpb.HealthCheckResponse_SERVING,
	}, nil
}

// Helper methods
func (s *WorkerServerMinimal) createResponseMetadata(ctx context.Context) *commonpb.ResponseMetadata {
	return &commonpb.ResponseMetadata{
		RequestId: fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Timestamp: timestamppb.Now(),
	}
}
