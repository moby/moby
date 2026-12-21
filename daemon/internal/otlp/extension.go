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
	// Save the error here so we can propagate it later to the init method
	// so it can be logged in the proper context.
	client, err := otlptrace.FromEnv()
	return &otlpForwarder{client: client, initErr: err}
}

type otlpForwarder struct {
	client  otlptrace.Client
	initErr error
}

func (e *otlpForwarder) ID() extensions.ExtensionID {
	return extensionID
}

func (e *otlpForwarder) Declaration() extensions.Declaration {
	var providers []extensions.Provider
	if e.client != nil {
		providers = []extensions.Provider{
			oteltracecollector.Point.Provide(e),
		}
	}
	return extensions.Declaration{
		ID:        extensionID,
		Providers: providers,
		Init:      e.init,
		Shutdown:  e.shutdown,
	}
}

func (e *otlpForwarder) init(ctx context.Context, _ extensions.Config, _ extensions.Resolver) error {
	if e.initErr != nil {
		log.G(ctx).WithError(e.initErr).Warn("Skipping OTLP trace forwarding: failed to create client from environment configuration")
		return nil
	}

	if e.client != nil {
		if err := e.client.Start(ctx); err != nil {
			log.G(ctx).WithError(err).Warn("Skipping OTLP trace forwarding: failed to start client")
			e.client = nil
		}
	} else {
		log.G(ctx).Debug("Skipping OTLP trace forwarding: not enabled through environment configuration")
	}
	return nil
}

func (e *otlpForwarder) shutdown(ctx context.Context) error {
	if e.client != nil {
		if err := e.client.Stop(ctx); err != nil {
			log.G(ctx).WithError(err).Error("Failed to stop OTLP trace forwarding client")
		}
	}
	return nil
}

func (e *otlpForwarder) ExportTraces(ctx context.Context, req *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	if e.client != nil {
		if err := e.client.UploadTraces(ctx, req.ResourceSpans); err != nil {
			return nil, err
		}
	}
	return &tracepb.ExportTraceServiceResponse{}, nil
}
