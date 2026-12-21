// Package tracev0 describes the otel trace extension point used for
// tying an otel collector to the moby daemon.
package tracev0

import (
	"context"

	"github.com/moby/extensions"
	"github.com/moby/extensions/clientpoint"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
)

type TraceServiceClient interface {
	ExportTraces(ctx context.Context, in *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error)
}

var Point = extensions.DefinePoint[TraceServiceClient]("org.mobyproject.extension.otel.collector.trace.v0")

var ClientPoint = clientpoint.Registration{
	Point: Point.ID(),
	Provider: func(conn grpc.ClientConnInterface) extensions.Provider {
		return Point.Provide(NewClient(conn))
	},
}

type grpcClient struct {
	client tracepb.TraceServiceClient
}

func NewClient(conn grpc.ClientConnInterface) TraceServiceClient {
	return &grpcClient{client: tracepb.NewTraceServiceClient(conn)}
}

func (c *grpcClient) ExportTraces(ctx context.Context, in *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	return c.client.Export(ctx, in)
}
