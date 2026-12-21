package buildkit

import (
	"context"

	"github.com/containerd/log"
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
	var providers []extensions.Provider
	if detect.Recorder != nil {
		providers = []extensions.Provider{
			oteltracecollector.Point.Provide(&traceSpanExporterForwarder{
				exporter: detect.Recorder,
			}),
		}
	}
	return extensions.Declaration{
		ID:        extensionID,
		Providers: providers,
		Init:      e.init,
	}
}

func (e *extension) init(ctx context.Context, _ extensions.Config, _ extensions.Resolver) error {
	if detect.Recorder == nil {
		log.G(ctx).Warn("buildkit trace recorder is not configured, traces may be missing from buildkit artifacts")
	}
	return nil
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
