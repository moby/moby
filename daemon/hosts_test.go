package daemon

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/containerd/containerd/v2/core/remotes/docker"
	"github.com/moby/moby/v2/daemon/config"
	"github.com/moby/moby/v2/daemon/pkg/registry"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestConfigureRegistryHosts(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	assert.NilError(t, err)

	tests := []struct {
		name     string
		host     string
		insecure bool
		wantHTTP bool
	}{
		{
			name:     "localhost insecure",
			host:     net.JoinHostPort("localhost", port),
			insecure: true,
			wantHTTP: true,
		},
		{
			name: "localhost secure",
			host: net.JoinHostPort("localhost", port),
		},
		{
			name:     "loopback insecure",
			host:     net.JoinHostPort("127.0.0.1", port),
			insecure: true,
			wantHTTP: true,
		},
		{
			name: "loopback secure",
			host: net.JoinHostPort("127.0.0.1", port),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hosts, err := configureRegistryHosts(tc.host, tc.insecure)
			assert.NilError(t, err)
			assert.Equal(t, len(hosts), 1)

			host := hosts[0]
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, host.Scheme+"://"+host.Host+"/v2/", http.NoBody)
			assert.NilError(t, err)

			resp, err := host.Client.Do(req)
			if resp != nil {
				defer func() { _ = resp.Body.Close() }()
			}

			if tc.wantHTTP {
				assert.NilError(t, err)
				assert.Equal(t, resp.StatusCode, http.StatusOK)
			} else {
				assert.Assert(t, err != nil)
			}
		})
	}
}

func TestMirrorsToHosts(t *testing.T) {
	pullCaps := docker.HostCapabilityPull | docker.HostCapabilityResolve | docker.HostCapabilityReferrers
	allCaps := docker.HostCapabilityPull | docker.HostCapabilityResolve | docker.HostCapabilityPush | docker.HostCapabilityReferrers
	defaultRegistry := testRegistryHost("https", "registry-1.docker.com", "/v2", allCaps)
	for _, tc := range []struct {
		mirrors  []string
		dhost    docker.RegistryHost
		expected []docker.RegistryHost
	}{
		{
			mirrors: []string{"https://localhost:5000"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"http://localhost:5000"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("http", "localhost:5000", "/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"http://localhost:5000/v2"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("http", "localhost:5000", "/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"localhost:5000"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"localhost:5000/trailingslash/"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/trailingslash/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"localhost:5000/2trailingslash//"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/2trailingslash/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"localhost:5000/v2/"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			mirrors: []string{"localhost:5000/base"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/base/v2", pullCaps),
				defaultRegistry,
			},
		},
		{
			// Legacy mirror configuration always appended /v2, keep functionality the same
			mirrors: []string{"localhost:5000/v2/base"},
			dhost:   defaultRegistry,
			expected: []docker.RegistryHost{
				testRegistryHost("https", "localhost:5000", "/v2/base/v2", pullCaps),
				defaultRegistry,
			},
		},
	} {
		actual := mirrorsToRegistryHosts(tc.mirrors, tc.dhost)

		assert.Check(t, is.DeepEqual(actual, tc.expected))
	}
}

func testRegistryHost(scheme, host, path string, caps docker.HostCapabilities) docker.RegistryHost {
	return docker.RegistryHost{
		Host:         host,
		Scheme:       scheme,
		Path:         path,
		Capabilities: caps,
	}
}

// TestRegistryHostsInsecureMirror checks that configuring a mirror as an
// insecure registry does not stop the registry it mirrors from verifying
// certificates.
func TestRegistryHostsInsecureMirror(t *testing.T) {
	t.Parallel()

	// The test server presents a certificate that is not signed by a known CA.
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	opts := registry.ServiceOptions{
		Mirrors:            []string{"https://mirror.example:5000"},
		InsecureRegistries: []string{"mirror.example:5000"},
	}
	svc, err := registry.NewService(opts)
	assert.NilError(t, err)

	d := &Daemon{registryService: svc}
	d.configStore.Store(&configStore{
		Config: config.Config{CommonConfig: config.CommonConfig{ServiceOptions: opts}},
	})

	hosts, err := d.RegistryHosts("docker.io")
	assert.NilError(t, err)
	assert.Assert(t, is.Len(hosts, 2))
	assert.Check(t, is.Equal(hosts[0].Host, "mirror.example:5000"))
	assert.Check(t, is.Equal(hosts[1].Host, registry.DefaultRegistryHost))

	tests := []struct {
		host             docker.RegistryHost
		wantVerifiedCert bool
	}{
		{host: hosts[0]},
		{host: hosts[1], wantVerifiedCert: true},
	}

	for _, tc := range tests {
		t.Run(tc.host.Host, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, http.NoBody)
			assert.NilError(t, err)

			resp, err := tc.host.Client.Do(req)
			if resp != nil {
				defer func() { _ = resp.Body.Close() }()
			}

			if tc.wantVerifiedCert {
				assert.Assert(t, err != nil)
			} else {
				assert.NilError(t, err)
				assert.Check(t, is.Equal(resp.StatusCode, http.StatusOK))
			}
		})
	}
}
