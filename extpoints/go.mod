module github.com/moby/moby/extpoints

go 1.26.0

require (
	github.com/moby/extensions v0.0.0-20261120190433-fb779cf107cd
	go.opentelemetry.io/proto/otlp v1.12.0
	google.golang.org/grpc v1.85.1
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/containerd/log v0.2.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261208174415-ec42e8b014cb // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb // indirect
)

tool github.com/moby/extensions/cmd/mobyextgen
