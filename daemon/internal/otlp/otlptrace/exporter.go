package otlptrace

import (
	"context"

	tracev0 "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/trace/v1"
)

type Exporter = otlptrace.Exporter

// New creates an otlptrace.Exporter with the more minimal interface
// defined in this package.
func New(ctx context.Context, client tracev0.TraceServiceClient) (*Exporter, error) {
	return otlptrace.New(ctx, &clientWrapper{client})
}

type clientWrapper struct {
	client tracev0.TraceServiceClient
}

// Start is tied to the lifecycle of the Exporter which isn't relevant
// for our purposes.
func (*clientWrapper) Start(context.Context) error {
	return nil
}

func (c *clientWrapper) UploadTraces(ctx context.Context, protoSpans []*tracev1.ResourceSpans) error {
	in := &tracepb.ExportTraceServiceRequest{
		ResourceSpans: protoSpans,
	}
	_, err := c.client.ExportTraces(ctx, in)
	return err
}

// Stop is tied to the lifecycle of the Exporter which isn't relevant
// for our purposes.
func (*clientWrapper) Stop(context.Context) error {
	return nil
}
