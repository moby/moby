package otlpbackend

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/containerd/log"
	"github.com/moby/extensions"
	otelmetricscollector "github.com/moby/moby/extpoints/otel/collector/metrics/v0"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Backend struct {
	traces  *traceForwarderService
	metrics *metricsForwarderService
}

func NewBackend(ctx context.Context, resolver extensions.Resolver) *Backend {
	return &Backend{
		traces:  newTraceForwarder(ctx, resolver),
		metrics: newMetricsForwarder(ctx, resolver),
	}
}

func (b *Backend) RegisterGRPC(gs *grpc.Server) {
	tracepb.RegisterTraceServiceServer(gs, b.traces)
	metricspb.RegisterMetricsServiceServer(gs, b.metrics)
}

type traceForwarderService struct {
	tracepb.UnimplementedTraceServiceServer
	clients []tracepb.TraceServiceClient
}

func newTraceForwarder(ctx context.Context, resolver extensions.Resolver) *traceForwarderService {
	var clients []tracepb.TraceServiceClient
	if resolver != nil {
		if providers, err := oteltracecollector.Point.All(resolver); err != nil {
			log.G(ctx).WithError(err).Warn("otel trace forwarder could not retrieve extension providers")
		} else {
			for _, provider := range providers {
				clients = append(clients, &traceExtensionForwarder{client: provider.Impl})
			}
		}
	}
	return &traceForwarderService{clients: clients}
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
	var (
		wg sync.WaitGroup

		mu               sync.Mutex
		partialResponses []*tracepb.ExportTracePartialSuccess
		errs             []error
	)
	for _, client := range s.clients {
		wg.Go(func() {
			resp, err := client.Export(ctx, req)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errs = append(errs, err)
			} else if partialSuccess := resp.GetPartialSuccess(); partialSuccess != nil {
				if partialSuccess.RejectedSpans > 0 || partialSuccess.ErrorMessage != "" {
					partialResponses = append(partialResponses, partialSuccess)
				}
			}
		})
	}
	wg.Wait()

	// At least one error occurred. Join the errors and return that here.
	if len(errs) > 0 {
		return nil, joinErrors(errs...)
	}

	switch len(partialResponses) {
	case 0:
		// Everything is normal.
		return &tracepb.ExportTraceServiceResponse{}, nil
	case 1:
		// If there's only one partial response, we can just return that directly.
		return &tracepb.ExportTraceServiceResponse{
			PartialSuccess: partialResponses[0],
		}, nil
	default:
		// Multiple services reported a partial response so aggregate them.
		var (
			rejectedSpans     int64
			errMessageBuilder strings.Builder
		)
		fmt.Fprintln(&errMessageBuilder, "Multiple services reported a partial success.")
		for _, partialResponse := range partialResponses {
			rejectedSpans += partialResponse.RejectedSpans
			fmt.Fprintf(&errMessageBuilder, "* %s (%d rejected spans)\n", partialResponse.ErrorMessage, partialResponse.RejectedSpans)
		}
		return &tracepb.ExportTraceServiceResponse{
			PartialSuccess: &tracepb.ExportTracePartialSuccess{
				RejectedSpans: rejectedSpans,
				ErrorMessage:  errMessageBuilder.String(),
			},
		}, nil
	}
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

func newMetricsForwarder(ctx context.Context, resolver extensions.Resolver) *metricsForwarderService {
	var clients []metricspb.MetricsServiceClient
	if resolver != nil {
		if providers, err := otelmetricscollector.Point.All(resolver); err != nil {
			log.G(ctx).WithError(err).Warn("otel metrics forwarder could not retrieve extension providers")
		} else {
			for _, provider := range providers {
				clients = append(clients, &metricsExtensionForwarder{client: provider.Impl})
			}
		}
	}
	return &metricsForwarderService{clients: clients}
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

	var (
		wg sync.WaitGroup

		mu               sync.Mutex
		partialResponses []*metricspb.ExportMetricsPartialSuccess
		errs             []error
	)
	for _, client := range s.clients {
		wg.Go(func() {
			resp, err := client.Export(ctx, req)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errs = append(errs, err)
			} else if partialSuccess := resp.GetPartialSuccess(); partialSuccess != nil {
				if partialSuccess.RejectedDataPoints > 0 || partialSuccess.ErrorMessage != "" {
					partialResponses = append(partialResponses, partialSuccess)
				}
			}
		})
	}
	wg.Wait()

	// At least one error occurred. Join the errors and return that here.
	if len(errs) > 0 {
		return nil, joinErrors(errs...)
	}

	switch len(partialResponses) {
	case 0:
		return &metricspb.ExportMetricsServiceResponse{}, nil
	case 1:
		// If there's only one partial response, we can just return that directly.
		return &metricspb.ExportMetricsServiceResponse{
			PartialSuccess: partialResponses[0],
		}, nil
	default:
		// Multiple services reported a partial response so aggregate them.
		var (
			rejectedDataPoints int64
			errMessageBuilder  strings.Builder
		)
		fmt.Fprintln(&errMessageBuilder, "Multiple services reported a partial success.")
		for _, partialResponse := range partialResponses {
			rejectedDataPoints += partialResponse.RejectedDataPoints
			fmt.Fprintf(&errMessageBuilder, "* %s (%d rejected data points)\n", partialResponse.ErrorMessage, partialResponse.RejectedDataPoints)
		}
		return &metricspb.ExportMetricsServiceResponse{
			PartialSuccess: &metricspb.ExportMetricsPartialSuccess{
				RejectedDataPoints: rejectedDataPoints,
				ErrorMessage:       errMessageBuilder.String(),
			},
		}, nil
	}
}

type metricsExtensionForwarder struct {
	client otelmetricscollector.MetricsServiceClient
}

func (fwd *metricsExtensionForwarder) Export(ctx context.Context, req *metricspb.ExportMetricsServiceRequest, _ ...grpc.CallOption) (*metricspb.ExportMetricsServiceResponse, error) {
	return fwd.client.ExportMetrics(ctx, req)
}

func joinErrors(errs ...error) error {
	err := errors.Join(errs...)

	codes := make([]codes.Code, len(errs))
	for i, err := range errs {
		codes[i] = status.Code(err)
	}

	// Choose the highest priority status code to return.
	code := slices.MaxFunc(codes, compareStatusCode)
	return status.Error(code, err.Error())
}

// statusCodePriority contains the priority list for grpc status codes.
// The lowest priority has the lowest number. The list should be in order of
// success as the lowest, retryable errors next, then non-retryable errors.
//
// Some codes are intentionally put in a certain order to denote severity while
// others are in an arbitrary order that only has a different priority to ensure
// a deterministic outcome.
var statusCodePriority = map[codes.Code]int{
	// Lowest priority is OK.
	codes.OK: 0,
	// Retryable status codes.
	codes.Canceled:         1, // intentional
	codes.DeadlineExceeded: 2, // intentional
	codes.Aborted:          3, // intentional
	codes.Unavailable:      4, // intentional
	codes.OutOfRange:       5, // arbitrary
	// Pseudo-retryable status codes.
	codes.ResourceExhausted: 6, // arbitrary
	// Non-retryable.
	codes.Unimplemented:      7,  // intentional
	codes.InvalidArgument:    8,  // arbitrary
	codes.FailedPrecondition: 9,  // arbitrary
	codes.NotFound:           10, // arbitrary
	codes.AlreadyExists:      11, // arbitrary
	codes.Unauthenticated:    12, // arbitrary
	codes.PermissionDenied:   13, // intentionally higher than unauthenticated
	codes.DataLoss:           14, // intentional
	codes.Internal:           15, // intentional
	codes.Unknown:            16, // intentional
}

func compareStatusCode(a, b codes.Code) int {
	priorityA := statusCodePriority[a]
	priorityB := statusCodePriority[b]
	if priorityA < priorityB {
		return -1
	} else if priorityA > priorityB {
		return 1
	} else {
		return 0
	}
}
