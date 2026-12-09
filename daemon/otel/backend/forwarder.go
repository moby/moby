package otelbackend

import (
	"context"

	"github.com/containerd/log"
	"github.com/moby/extensions"
	otelmetricscollector "github.com/moby/moby/extpoints/otel/collector/metrics/v0"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

type Backend struct {
	resolver extensions.Resolver
}

func NewBackend(resolver extensions.Resolver) *Backend {
	return &Backend{resolver: resolver}
}

func (b *Backend) RegisterGRPC(gs grpc.ServiceRegistrar) {
	b.registerTracerForwarder(context.Background(), gs)
	b.registerMetricsForwarder(context.Background(), gs)
}

func (b *Backend) registerTracerForwarder(ctx context.Context, gs grpc.ServiceRegistrar) {
	var clients []tracepb.TraceServiceClient
	if b.resolver != nil {
		if providers, err := oteltracecollector.Point.All(b.resolver); err != nil {
			log.G(ctx).WithError(err).Warn("in-process otel trace forwarder extension could not retrieve extension providers")
		} else {
			for _, provider := range providers {
				clients = append(clients, &traceExtensionForwarder{client: provider.Impl})
			}
		}
	}
	tracepb.RegisterTraceServiceServer(gs, &traceForwarderService{clients: clients})
}

func (b *Backend) registerMetricsForwarder(ctx context.Context, gs grpc.ServiceRegistrar) {
	var clients []metricspb.MetricsServiceClient
	if b.resolver != nil {
		if providers, err := otelmetricscollector.Point.All(b.resolver); err != nil {
			log.G(ctx).WithError(err).Warn("in-process otel metrics forwarder extension could not retrieve extension providers")
		} else {
			for _, provider := range providers {
				clients = append(clients, &metricsExtensionForwarder{client: provider.Impl})
			}
		}
	}
	metricspb.RegisterMetricsServiceServer(gs, &metricsForwarderService{clients: clients})
}

type traceForwarderService struct {
	tracepb.UnimplementedTraceServiceServer
	clients []tracepb.TraceServiceClient
}

func (s *traceForwarderService) Export(ctx context.Context, req *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	if len(s.clients) == 0 {
		// No locations to forward to so just say we accepted it and exit early.
		// Prevents extra allocations that would happen otherwise.
		return &tracepb.ExportTraceServiceResponse{}, nil
	} else if len(s.clients) == 1 {
		// No need to create a wait group if we only have one.
		client := s.clients[0]
		return client.Export(ctx, req)
	}

	// Export to multiple locations at once.
	// Might want to limit this with some kind of semaphore or thread pool to prevent
	// unbounded creation of goroutines in the future.
	var eg errgroup.Group
	for _, client := range s.clients {
		eg.Go(func() error {
			_, err := client.Export(ctx, req)
			return err
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return &tracepb.ExportTraceServiceResponse{}, nil
}

type traceExtensionForwarder struct {
	client oteltracecollector.TraceServiceClient
}

func (fwd *traceExtensionForwarder) Export(ctx context.Context, req *tracepb.ExportTraceServiceRequest, _ ...grpc.CallOption) (*tracepb.ExportTraceServiceResponse, error) {
	return fwd.client.ExportTraces(ctx, req)
}

type metricsForwarderService struct {
	metricspb.UnimplementedMetricsServiceServer
	clients []metricspb.MetricsServiceClient
}

func (s *metricsForwarderService) Export(ctx context.Context, req *metricspb.ExportMetricsServiceRequest) (*metricspb.ExportMetricsServiceResponse, error) {
	if len(s.clients) == 0 {
		// No locations to forward to so just say we accepted it and exit early.
		// Prevents extra allocations that would happen otherwise.
		return &metricspb.ExportMetricsServiceResponse{}, nil
	} else if len(s.clients) == 1 {
		// No need to create a wait group if we only have one.
		client := s.clients[0]
		return client.Export(ctx, req)
	}

	var eg errgroup.Group
	for _, client := range s.clients {
		eg.Go(func() error {
			_, err := client.Export(ctx, req)
			return err
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return &metricspb.ExportMetricsServiceResponse{}, nil
}

type metricsExtensionForwarder struct {
	client otelmetricscollector.MetricsServiceClient
}

func (fwd *metricsExtensionForwarder) Export(ctx context.Context, req *metricspb.ExportMetricsServiceRequest, _ ...grpc.CallOption) (*metricspb.ExportMetricsServiceResponse, error) {
	return fwd.client.ExportMetrics(ctx, req)
}
