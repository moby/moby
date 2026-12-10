package command

import (
	"os"

	"github.com/containerd/log"
	"google.golang.org/grpc/grpclog"
)

var _ grpclog.LoggerV2 = (*grpcLogger)(nil)

// grpcLogBackend defines the subset of the daemon's logging API
// required by grpcLogger.
type grpcLogBackend interface {
	Log(log.Level, ...any)
	Logf(log.Level, string, ...any)
	Logln(log.Level, ...any)
}

// grpcLogger adapts the gRPC logging API to the daemon's logger.
//
// gRPC uses info and warning levels for many messages that are primarily
// useful for debugging. Map these to lower severity levels to reduce
// log verbosity during normal operation.
type grpcLogger struct {
	grpcLogBackend
}

var _ grpclog.LoggerV2 = (*grpcLogger)(nil)

func (l *grpcLogger) Info(args ...any) {
	l.Log(log.TraceLevel, args...)
}

func (l *grpcLogger) Infof(format string, args ...any) {
	l.Logf(log.TraceLevel, format, args...)
}

func (l *grpcLogger) Infoln(args ...any) {
	l.Logln(log.TraceLevel, args...)
}

func (l *grpcLogger) Warning(args ...any) {
	l.Log(log.DebugLevel, args...)
}

func (l *grpcLogger) Warningf(format string, args ...any) {
	l.Logf(log.DebugLevel, format, args...)
}

func (l *grpcLogger) Warningln(args ...any) {
	l.Logln(log.DebugLevel, args...)
}

func (l *grpcLogger) Error(args ...any) {
	l.Log(log.WarnLevel, args...)
}

func (l *grpcLogger) Errorf(format string, args ...any) {
	l.Logf(log.WarnLevel, format, args...)
}

func (l *grpcLogger) Errorln(args ...any) {
	l.Logln(log.WarnLevel, args...)
}

func (l *grpcLogger) Fatal(args ...any) {
	l.Log(log.FatalLevel, args...)
	// Preserve gRPC's behavior of exiting directly, independently of the logging backend.
	os.Exit(1)
}

func (l *grpcLogger) Fatalf(format string, args ...any) {
	l.Logf(log.FatalLevel, format, args...)
	// Preserve gRPC's behavior of exiting directly, independently of the logging backend.
	os.Exit(1)
}

func (l *grpcLogger) Fatalln(args ...any) {
	l.Logln(log.FatalLevel, args...)
	// Preserve gRPC's behavior of exiting directly, independently of the logging backend.
	os.Exit(1)
}

// V reports whether the given verbosity level is enabled.
func (l *grpcLogger) V(level int) bool {
	// Preserve gRPC's default verbosity of zero.
	//
	// TODO(thaJeztah): Connect this to the daemon's log level to enable additional gRPC diagnostics when running at trace level.
	return level <= 0
}
