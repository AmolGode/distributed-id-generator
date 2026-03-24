package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amolgode/id-service/idpb"
	"github.com/amolgode/id-service/snowflake"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

var (
	requestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "id_service_requests_total",
			Help: "Total number of GenerateID requests",
		},
		[]string{"service_name"},
	)
	requestLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "id_service_latency_seconds",
			Help:    "Latency of GenerateID requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service_name"},
	)
)

func init() {
	prometheus.MustRegister(requestCount, requestLatency)
}

type server struct {
	idpb.UnimplementedIDServiceServer
	gen *snowflake.Generator
}

func (s *server) GenerateID(ctx context.Context, req *idpb.GenerateIDRequest) (*idpb.GenerateIDResponse, error) {
	start := time.Now()
	defer func() {
		requestLatency.WithLabelValues(req.ServiceName).Observe(time.Since(start).Seconds())
		requestCount.WithLabelValues(req.ServiceName).Inc()
	}()

	id := s.gen.Generate()
	return &idpb.GenerateIDResponse{
		Id:          fmt.Sprintf("%d", id),
		GeneratedAt: time.Now().UnixMilli(),
	}, nil
}

func main() {
	gen := snowflake.New(1) // machine ID = 1

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// TLS credentials
	creds, err := credentials.NewServerTLSFromFile("certs/server.crt", "certs/server.key")
	if err != nil {
		log.Fatalf("failed to load TLS certs: %v", err)
	}
	s := grpc.NewServer(grpc.Creds(creds))
	idpb.RegisterIDServiceServer(s, &server{gen: gen})

	// Health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Prometheus metrics endpoint
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("Metrics server running on :9091")
		if err := http.ListenAndServe(":9091", nil); err != nil {
			log.Fatalf("metrics server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		fmt.Println("Shutting down gracefully...")
		s.GracefulStop()
	}()

	fmt.Println("ID Service running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
