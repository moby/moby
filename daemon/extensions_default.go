package daemon

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/moby/extensions"
	"github.com/moby/extensions/clientpoint"
	"github.com/moby/extensions/serverpoint"
	"github.com/moby/moby/v2/daemon/config"
	buildkit "github.com/moby/moby/v2/daemon/internal/builder-next"
	"github.com/moby/moby/v2/daemon/internal/extensionapi"
	"github.com/moby/moby/v2/daemon/internal/extensionconfig"
	"github.com/moby/moby/v2/daemon/internal/extensionstorage/bbolt"
	"github.com/moby/moby/v2/daemon/internal/jobs"
	"github.com/moby/moby/v2/daemon/internal/otlp"

	containernamegeneratorpb "github.com/moby/moby/extpoints/containernamegenerator/v0/protogen"
	containerstatepb "github.com/moby/moby/extpoints/containerstate/v0/protogen"
	daemonapipb "github.com/moby/moby/extpoints/daemonapi/v0/protogen"
	daemonconfigpb "github.com/moby/moby/extpoints/daemonconfig/v0/protogen"
	jobspb "github.com/moby/moby/extpoints/jobs/api/v0/protogen"
	otelmetricscollector "github.com/moby/moby/extpoints/otel/collector/metrics/v0"
	oteltracecollector "github.com/moby/moby/extpoints/otel/collector/trace/v0"
	servicenamegeneratorpb "github.com/moby/moby/extpoints/servicenamegenerator/v0/protogen"
	storagepb "github.com/moby/moby/extpoints/storage/kv/v0/protogen"
	namesgeneratorlegacy "github.com/moby/moby/v2/internal/namesgenerator/legacy"
)

// builtinExtensions lists in-tree extensions that should be available in the
// engine by default.
func builtinExtensions() []extensions.Extension {
	return []extensions.Extension{
		namesgeneratorlegacy.Extension,
		bbolt.Extension,
		buildkit.Extension,
		otlp.NewExtension(),
	}
}

// optionalExtensions lists built-ins that remain inactive until explicitly
// enabled through extensions.enable.
func optionalExtensions() []extensions.Extension {
	return []extensions.Extension{
		jobs.NewExtension(),
	}
}

// daemonExtensions declares extensions that need daemon-owned state.
// Ordinary builtin definitions obtain their bootstrap settings through points.
func (daemon *Daemon) daemonExtensions() []extensions.Extension {
	cfg := daemon.Config()
	return []extensions.Extension{
		extensionconfig.New(&cfg),
		newMonolithExtension(daemon),
		extensionapi.New(daemon.extensionAPIEndpoint),
	}
}

// selectBuiltinExtensions applies activation settings to whole extensions.
// Provider conflicts and required dependencies are validated by the host.
func selectBuiltinExtensions(cfg config.ExtensionsConfig, defaults, optional []extensions.Extension) ([]extensions.Extension, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	all := slices.Concat(defaults, optional)
	enabled := make(map[string]bool, len(all))
	for _, ext := range optional {
		enabled[string(ext.Declaration().ID)] = false
	}
	for _, ext := range defaults {
		enabled[string(ext.Declaration().ID)] = true
	}
	for _, id := range slices.Concat(cfg.Enable, cfg.Disable) {
		if _, known := enabled[id]; !known {
			return nil, fmt.Errorf("extensions: unknown built-in extension %q (available: %s)", id, strings.Join(slices.Sorted(maps.Keys(enabled)), ", "))
		}
	}
	for _, id := range cfg.Enable {
		enabled[id] = true
	}
	for _, id := range cfg.Disable {
		enabled[id] = false
	}
	return slices.DeleteFunc(all, func(ext extensions.Extension) bool {
		return !enabled[string(ext.Declaration().ID)]
	}), nil
}

// clientProviders lists generated client wiring for points that launched
// extensions may provide.
//
// A point that's simply exposed as a service by an extension DOES NOT need to
// be in this list.
// This list only contains points that the daemon calls directly.
func clientProviders() []clientpoint.Registration {
	return []clientpoint.Registration{
		containernamegeneratorpb.ClientPoint,
		servicenamegeneratorpb.ClientPoint,
		oteltracecollector.ClientPoint,
		otelmetricscollector.ClientPoint,
	}
}

// offeredPointServers lists generated server wiring for points that built-in
// extensions offer through servicev0.Offer.
// Missing entries fail daemon startup if the offering extension is enabled.
// Out-of-process extensions register their own servers and need no entries here.
// Points that are not offered and service.grpc services also need no entries.
func offeredPointServers() []serverpoint.Registration {
	return []serverpoint.Registration{
		jobspb.ServerPoint,
	}
}

// dependencyProviders lists points that external extensions may call back
// into.
// Points not in this list will not be able to used as dependencies.
func dependencyProviders() []serverpoint.Registration {
	return []serverpoint.Registration{
		storagepb.ServerPoint,
		daemonconfigpb.ServerPoint,
		containerstatepb.ServerPoint,
		daemonapipb.ServerPoint,
	}
}
