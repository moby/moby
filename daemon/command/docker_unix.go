//go:build unix

package command

import (
	"context"
	"io"

	"github.com/containerd/log"
	"google.golang.org/grpc/grpclog"
)

func runDaemon(ctx context.Context, cli *daemonCLI) error {
	return cli.start(ctx)
}

func initLogging(_, stderr io.Writer) {
	log.L.Logger.SetOutput(stderr)
	grpclog.SetLoggerV2(&grpcLogger{
		grpcLogBackend: log.L.WithField("library", "grpc"),
	})
}
