package daemon

import (
	"context"
	"errors"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"gotest.tools/v3/assert"
)

func TestTracerProviderTracer(t *testing.T) {
	sdkProvider := sdktrace.NewTracerProvider()
	var provider trace.TracerProvider = &tracerProvider{sdkProvider: sdkProvider}
	opt := trace.WithInstrumentationVersion("v1")
	assert.Equal(t, provider.Tracer("test", opt), sdkProvider.Tracer("test", opt))
}

func TestTracerProviderLifecycle(t *testing.T) {
	ctx := t.Context()
	provider := &tracerProvider{}
	assert.NilError(t, provider.ForceFlush(ctx))
	assert.NilError(t, provider.Shutdown(ctx))

	flushErr := errors.New("flush failed")
	provider.forceFlush = func(got context.Context) error {
		assert.Equal(t, got, ctx)
		return flushErr
	}
	shutdownErr := errors.New("shutdown failed")
	provider.shutdown = func(got context.Context) error {
		assert.Equal(t, got, ctx)
		return shutdownErr
	}
	assert.Equal(t, provider.ForceFlush(ctx), flushErr)
	assert.Equal(t, provider.Shutdown(ctx), shutdownErr)
}
