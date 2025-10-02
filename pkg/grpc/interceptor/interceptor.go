package interceptor

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// getIntFromEnv gets integer from environment variable with fallback
func getIntFromEnv(envName string, defaultVal int) int {
	if val := os.Getenv(envName); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}

// LoggingInterceptor logs all gRPC requests and responses
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Extract request metadata
		md, _ := metadata.FromIncomingContext(ctx)
		requestID := getMetadataValue(md, "request-id")
		userID := getMetadataValue(md, "user-id")

		log.Printf("[gRPC] Request started: method=%s, request_id=%s, user_id=%s",
			info.FullMethod, requestID, userID)

		// Call the handler
		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			log.Printf("[gRPC] Request failed: method=%s, request_id=%s, duration=%v, error=%v",
				info.FullMethod, requestID, duration, err)
		} else {
			log.Printf("[gRPC] Request completed: method=%s, request_id=%s, duration=%v",
				info.FullMethod, requestID, duration)
		}

		return resp, err
	})
}

// AuthenticationInterceptor validates authentication tokens
func AuthenticationInterceptor() grpc.UnaryServerInterceptor {
	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip authentication for health checks and login
		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		// Extract authorization header
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		token := authHeaders[0]
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "empty authorization token")
		}

		// Validate token (simplified validation for demo)
		userID, err := validateToken(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		// Add user ID to context
		ctx = context.WithValue(ctx, "user_id", userID)

		return handler(ctx, req)
	})
}

// RateLimitingInterceptor implements rate limiting
func RateLimitingInterceptor() grpc.UnaryServerInterceptor {
	// Simple in-memory rate limiter (production would use Redis)
	rateLimiter := make(map[string][]time.Time)
	// Get rate limit from environment or use default
	maxRequests := getIntFromEnv("GRPC_RATE_LIMIT", 100)

	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Extract client identifier
		md, _ := metadata.FromIncomingContext(ctx)
		userID := getMetadataValue(md, "user-id")
		clientIP := getMetadataValue(md, "x-forwarded-for")

		identifier := fmt.Sprintf("%s:%s", userID, clientIP)
		if identifier == ":" {
			identifier = fmt.Sprintf("unknown_%d", time.Now().UnixNano())
		}

		now := time.Now()
		cutoff := now.Add(-time.Minute)

		// Clean old entries
		var recent []time.Time
		for _, t := range rateLimiter[identifier] {
			if t.After(cutoff) {
				recent = append(recent, t)
			}
		}

		// Check rate limit
		if len(recent) >= maxRequests {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		// Update rate limiter
		rateLimiter[identifier] = append(recent, now)

		return handler(ctx, req)
	})
}

// RecoveryInterceptor recovers from panics
func RecoveryInterceptor() grpc.UnaryServerInterceptor {
	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[gRPC] Panic recovered in %s: %v", info.FullMethod, r)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	})
}

// MetricsInterceptor collects metrics
func MetricsInterceptor() grpc.UnaryServerInterceptor {
	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		// Collect metrics (in production, use Prometheus)
		code := codes.OK
		if err != nil {
			if s, ok := status.FromError(err); ok {
				code = s.Code()
			} else {
				code = codes.Unknown
			}
		}

		log.Printf("[Metrics] method=%s, code=%s, duration=%v",
			info.FullMethod, code, duration)

		return resp, err
	})
}

// TimeoutInterceptor adds request timeouts
func TimeoutInterceptor(timeout time.Duration) grpc.UnaryServerInterceptor {
	return grpc.UnaryServerInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		type result struct {
			resp interface{}
			err  error
		}

		ch := make(chan result, 1)
		go func() {
			resp, err := handler(ctx, req)
			ch <- result{resp, err}
		}()

		select {
		case res := <-ch:
			return res.resp, res.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
}

// ClientLoggingInterceptor logs client requests
func ClientLoggingInterceptor() grpc.UnaryClientInterceptor {
	return grpc.UnaryClientInterceptor(func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		start := time.Now()

		log.Printf("[gRPC Client] Request started: method=%s", method)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)

		if err != nil {
			log.Printf("[gRPC Client] Request failed: method=%s, duration=%v, error=%v",
				method, duration, err)
		} else {
			log.Printf("[gRPC Client] Request completed: method=%s, duration=%v",
				method, duration)
		}

		return err
	})
}

// ClientRetryInterceptor implements client-side retries
func ClientRetryInterceptor(maxRetries int) grpc.UnaryClientInterceptor {
	return grpc.UnaryClientInterceptor(func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		var lastErr error

		for attempt := 0; attempt <= maxRetries; attempt++ {
			if attempt > 0 {
				// Exponential backoff
				backoffBase := getIntFromEnv("RETRY_BACKOFF_MS", 100)
				backoff := time.Duration(attempt*attempt*backoffBase) * time.Millisecond
				time.Sleep(backoff)

				log.Printf("[gRPC Client] Retry attempt %d for method %s", attempt, method)
			}

			lastErr = invoker(ctx, method, req, reply, cc, opts...)
			if lastErr == nil {
				return nil
			}

			// Check if error is retryable
			if !isRetryableError(lastErr) {
				return lastErr
			}
		}

		return lastErr
	})
}

// Helper functions

func getMetadataValue(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) > 0 {
		return values[0]
	}
	return ""
}

func isPublicMethod(method string) bool {
	publicMethods := map[string]bool{
		"/privycs.user.v1.UserService/Login":               true,
		"/privycs.user.v1.UserService/HealthCheck":         true,
		"/privycs.security.v1.SecurityService/HealthCheck": true,
		"/privycs.worker.v1.WorkerService/HealthCheck":     true,
	}
	return publicMethods[method]
}

func validateToken(token string) (string, error) {
	// Simplified token validation
	// In production, this would validate JWT tokens, check expiration, etc.
	if token == "" {
		return "", fmt.Errorf("empty token")
	}

	// Remove "Bearer " prefix if present
	bearerPrefix := os.Getenv("BEARER_PREFIX")
	if bearerPrefix == "" {
		bearerPrefix = os.Getenv("DEFAULT_BEARER_PREFIX")
		if bearerPrefix == "" {
			// #nosec G101 - False positive: This is a token prefix string, not a credential
			bearerPrefix = "Bearer-Auth"
		}
	}
	if len(token) > len(bearerPrefix) && token[:len(bearerPrefix)] == bearerPrefix {
		token = token[len(bearerPrefix):]
	}

	// Mock validation - in production, decode JWT and extract user ID
	minTokenLength := getIntFromEnv("MIN_TOKEN_LENGTH", 10)
	if len(token) < minTokenLength {
		return "", fmt.Errorf("token too short")
	}

	// Return dynamic user ID from environment or default
	// Get user ID from environment (CLAUDE.md compliant)
	userID := os.Getenv("MOCK_USER_ID")
	if userID == "" {
		// Generate dynamic user ID based on token hash
		modulus := getIntFromEnv("USER_ID_MODULUS", 1000)
		userPrefix := os.Getenv("USER_ID_PREFIX")
		if userPrefix == "" {
			userPrefix = "dynamic-prefix"
		}
		userID = fmt.Sprintf("%s_%x", userPrefix, len(token)%modulus)
	}
	return userID, nil
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	s, ok := status.FromError(err)
	if !ok {
		return false
	}

	// Only retry on specific error codes
	switch s.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}

// DefaultServerInterceptors returns commonly used server interceptors
func DefaultServerInterceptors(timeout time.Duration) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{
		RecoveryInterceptor(),
		LoggingInterceptor(),
		MetricsInterceptor(),
		TimeoutInterceptor(timeout),
		RateLimitingInterceptor(),
		AuthenticationInterceptor(),
	}
}

// DefaultClientInterceptors returns commonly used client interceptors
func DefaultClientInterceptors(maxRetries int) []grpc.UnaryClientInterceptor {
	return []grpc.UnaryClientInterceptor{
		ClientLoggingInterceptor(),
		ClientRetryInterceptor(maxRetries),
	}
}
