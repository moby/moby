package buildkit

import (
	"context"

	"github.com/moby/buildkit/util/tracing/detect"
	"github.com/moby/buildkit/util/tracing/transform"
	"github.com/moby/extensions"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
)

const extensionID extensions.ExtensionID = "org.mobyproject.buildkit.v0"

var Extension extensions.Extension = &extension{}

type extension struct{}

func (e *extension) ID() extensions.ExtensionID {
	return extensionID
}

func (e *extension) Declaration() extensions.Declaration {
	return extensions.Declaration{
		ID: extensionID,
		Providers: []extensions.Provider{
			oteltracecollector.Point.Provide(&traceSpanExporterForwarder{
				exporter: detect.Recorder,
			}),
		},
	}
}

type traceSpanExporterForwarder struct {
	exporter sdktrace.SpanExporter
}

func (fwd *traceSpanExporterForwarder) ExportTraces(ctx context.Context, req *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	spans := transform.Spans(req.ResourceSpans)
	if err := fwd.exporter.ExportSpans(ctx, spans); err != nil {
		return nil, err
	}
	return &tracepb.ExportTraceServiceResponse{}, nil
}
