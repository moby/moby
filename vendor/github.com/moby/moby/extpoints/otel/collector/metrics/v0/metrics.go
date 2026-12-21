// Package metricsv0 describes the otel metrics extension point used for
// tying an otel collector to the moby daemon.
package metricsv0

import (
	"context"

	"github.com/moby/extensions"
	"github.com/moby/extensions/clientpoint"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	"google.golang.org/grpc"
)

type MetricsServiceClient interface {
	ExportMetrics(ctx context.Context, in *metricspb.ExportMetricsServiceRequest) (*metricspb.ExportMetricsServiceResponse, error)
}

var Point = extensions.DefinePoint[MetricsServiceClient]("org.mobyproject.extension.otel.collector.metrics.v0")

var ClientPoint = clientpoint.Registration{
	Point: Point.ID(),
	Provider: func(conn grpc.ClientConnInterface) extensions.Provider {
		return Point.Provide(NewClient(conn))
	},
}

type grpcClient struct {
	client metricspb.MetricsServiceClient
}

func NewClient(conn grpc.ClientConnInterface) MetricsServiceClient {
	return &grpcClient{client: metricspb.NewMetricsServiceClient(conn)}
}

func (c *grpcClient) ExportMetrics(ctx context.Context, in *metricspb.ExportMetricsServiceRequest) (*metricspb.ExportMetricsServiceResponse, error) {
	return c.client.Export(ctx, in)
}
