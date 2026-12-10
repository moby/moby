package otlp

import (
	"context"

	"github.com/containerd/log"
	"github.com/moby/extensions"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	"github.com/moby/moby/v2/daemon/internal/otlp/otlptrace"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
)

const extensionID extensions.ExtensionID = "org.mobyproject.otlp.forwarder.v0"

func NewExtension() extensions.Extension {
	return &otlpForwarder{}
}

type otlpForwarder struct {
	traceClient otlptrace.Client
}

func (e *otlpForwarder) ID() extensions.ExtensionID {
	return extensionID
}

func (e *otlpForwarder) Declaration() extensions.Declaration {
	return extensions.Declaration{
		ID: extensionID,
		Providers: []extensions.Provider{
			oteltracecollector.Point.Provide(e),
		},
		Init:     e.init,
		Shutdown: e.shutdown,
	}
}

func (e *otlpForwarder) init(ctx context.Context, _ extensions.Config, _ extensions.Resolver) error {
	if client, err := otlptrace.NewClientFromEnv(ctx); err != nil {
		log.G(ctx).WithError(err).Error("Failed to create trace client from environment for trace forwarder")
	} else if client != nil {
		e.traceClient = client
	}
	return nil
}

func (e *otlpForwarder) shutdown(ctx context.Context) error {
	if e.traceClient != nil {
		return e.traceClient.Stop(ctx)
	}
	return nil
}

func (e *otlpForwarder) ExportTraces(ctx context.Context, req *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	if e.traceClient != nil {
		if err := e.traceClient.UploadTraces(ctx, req.ResourceSpans); err != nil {
			return nil, err
		}
	}
	return &tracepb.ExportTraceServiceResponse{}, nil
}
