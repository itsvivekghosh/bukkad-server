package interceptor

import (
	"context"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	grpcRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_requests_total",
		Help: "Total number of gRPC requests",
	}, []string{"service", "method", "status"})

	grpcRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_request_duration_seconds",
		Help:    "gRPC request latency in seconds",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"service", "method"})

	grpcRequestSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_request_size_bytes",
		Help:    "gRPC request size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	grpcResponseSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_response_size_bytes",
		Help:    "gRPC response size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	grpcActiveRequests = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "grpc_active_requests",
		Help: "Number of active gRPC requests",
	}, []string{"service", "method"})
)

func MetricsInterceptor(serviceName string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		method := extractMethodName(info.FullMethod)

		grpcActiveRequests.WithLabelValues(serviceName, method).Inc()
		defer grpcActiveRequests.WithLabelValues(serviceName, method).Dec()

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		st := status.Convert(err)

		grpcRequestsTotal.WithLabelValues(serviceName, method, st.Code().String()).Inc()
		grpcRequestDuration.WithLabelValues(serviceName, method).Observe(duration.Seconds())

		return resp, err
	}
}

func MetricsStreamInterceptor(serviceName string) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		method := extractMethodName(info.FullMethod)

		grpcActiveRequests.WithLabelValues(serviceName, method).Inc()
		defer grpcActiveRequests.WithLabelValues(serviceName, method).Dec()

		err := handler(srv, ss)

		duration := time.Since(start)
		st := status.Convert(err)

		grpcRequestsTotal.WithLabelValues(serviceName, method, st.Code().String()).Inc()
		grpcRequestDuration.WithLabelValues(serviceName, method).Observe(duration.Seconds())

		return err
	}
}

func ClientMetricsInterceptor(serviceName string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		m := extractMethodName(method)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)
		st := status.Convert(err)

		grpcRequestsTotal.WithLabelValues(serviceName, m, st.Code().String()).Inc()
		grpcRequestDuration.WithLabelValues(serviceName, m).Observe(duration.Seconds())

		return err
	}
}

func extractMethodName(fullMethod string) string {
	// Convert /package.Service/Method to Service.Method
	parts := splitMethod(fullMethod)
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1]
	}
	return fullMethod
}

func splitMethod(s string) []string {
	parts := strings.Split(s, "/")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}