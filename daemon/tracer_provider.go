package daemon

import (
	"context"

	"github.com/containerd/log"
	"github.com/moby/buildkit/util/tracing/detect"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	"github.com/moby/moby/v2/daemon/internal/otlp/otlptrace"
	"go.opentelemetry.io/contrib/processors/baggagecopy"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
	"go.opentelemetry.io/otel/trace/noop"
)

func (daemon *Daemon) TracerProvider() trace.TracerProvider {
	if daemon.tracerProvider != nil {
		return daemon.tracerProvider
	}
	return noop.NewTracerProvider()
}

func (daemon *Daemon) newTracerProvider(ctx context.Context) *tracerProvider {
	var opts []sdktrace.TracerProviderOption

	if exp, err := detect.NewSpanExporter(ctx); err == nil {
		if !detect.IsNoneSpanExporter(exp) {
			opts = append(opts, sdktrace.WithBatcher(exp))
		}
	} else {
		log.G(ctx).WithError(err).Warn("Failed to initialize tracing, skipping")
	}

	if providers, err := oteltracecollector.Point.All(daemon.extensionHost); err == nil {
		if len(providers) > 0 {
			for _, provider := range providers {
				if exp, err := otlptrace.New(ctx, provider.Impl); err == nil {
					opts = append(opts, sdktrace.WithBatcher(exp))
				} else {
					log.G(ctx).WithError(err).Warnf("Failed to initialize otlp trace exporter for extension id=%s", provider.Identity.ID)
				}
			}
		}
	} else {
		log.G(ctx).WithError(err).Warn("Failed to look up extension host providers for tracing, skipping")
	}

	if len(opts) == 0 {
		// We have no valid span exporters so use a noop tracer provider.
		log.G(ctx).Info("OTEL tracing is not required, using no-op tracer provider")
		return &tracerProvider{
			sdkProvider: noop.NewTracerProvider(),
		}
	}

	opts = append(opts,
		sdktrace.WithResource(resource.Default()),
		// TODO(jsternberg): Investigate if this is needed here. It's a bit strange
		// that this is selectively added as it should always be added or not,
		// but I suspect this tracer provider is never used in the buildkit path
		// and so including this recorder is a no-op.
		//
		// Either way, this should either always be added (in which case the no-op one is wrong)
		// or never be added (in which case this line is wrong).
		//
		// This is mostly just kept here right now to stick with the existing logic that was
		// previously in otelutil that this method is replacing.
		sdktrace.WithSyncer(detect.Recorder),
		sdktrace.WithSpanProcessor(baggagecopy.NewSpanProcessor(func(member baggage.Member) bool { return true })),
	)

	tp := sdktrace.NewTracerProvider(opts...)
	return &tracerProvider{
		sdkProvider: tp,
		shutdown:    tp.Shutdown,
		forceFlush:  tp.ForceFlush,
	}
}

type tracerProvider struct {
	embedded.TracerProvider

	sdkProvider trace.TracerProvider
	shutdown    func(context.Context) error
	forceFlush  func(context.Context) error
}

// Tracer returns a tracer from the underlying provider.
func (p *tracerProvider) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	return p.sdkProvider.Tracer(name, opts...)
}

// Shutdown shuts down the underlying provider if it supports shutdown.
func (p *tracerProvider) Shutdown(ctx context.Context) error {
	if p.shutdown != nil {
		return p.shutdown(ctx)
	}
	return nil
}

// ForceFlush flushes pending spans if the underlying provider supports flushing.
func (p *tracerProvider) ForceFlush(ctx context.Context) error {
	if p.forceFlush != nil {
		return p.forceFlush(ctx)
	}
	return nil
}
