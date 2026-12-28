package authorization

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moby/moby/v2/pkg/plugingetter"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestMiddleware(t *testing.T) {
	pluginNames := []string{"testPlugin1", "testPlugin2"}
	var pluginGetter plugingetter.PluginGetter
	m := NewMiddleware(pluginNames, pluginGetter)
	authPlugins := m.getAuthzPlugins()
	assert.Equal(t, 2, len(authPlugins))
	assert.Equal(t, pluginNames[0], authPlugins[0].Name())
	assert.Equal(t, pluginNames[1], authPlugins[1].Name())
}

func TestNewResponseModifier(t *testing.T) {
	recorder := httptest.NewRecorder()
	modifier := NewResponseModifier(recorder)
	modifier.Header().Set("H1", "V1")
	modifier.Write([]byte("body"))
	assert.Assert(t, !modifier.Hijacked())
	modifier.WriteHeader(http.StatusInternalServerError)
	assert.Assert(t, modifier.RawBody() != nil)

	raw, err := modifier.RawHeaders()
	assert.Assert(t, raw != nil)
	assert.NilError(t, err)

	headerData := strings.Split(strings.TrimSpace(string(raw)), ":")
	assert.Equal(t, "H1", strings.TrimSpace(headerData[0]))
	assert.Equal(t, "V1", strings.TrimSpace(headerData[1]))

	modifier.Flush()
	modifier.FlushAll()

	if recorder.Header().Get("H1") != "V1" {
		t.Fatalf("Header value must exists %s", recorder.Header().Get("H1"))
	}
}

func setAuthzPlugins(m *Middleware, plugins []Plugin) {
	m.mu.Lock()
	m.plugins = plugins
	m.mu.Unlock()
}

// recordingPlugin records the request it is asked to authorize and allows it.
type recordingPlugin struct {
	request *Request
}

func (p *recordingPlugin) Name() string { return "recordingPlugin" }

func (p *recordingPlugin) AuthZRequest(req *Request) (*Response, error) {
	p.request = req
	return &Response{Allow: true}, nil
}

func (p *recordingPlugin) AuthZResponse(*Request) (*Response, error) {
	return &Response{Allow: true}, nil
}

// TestMiddlewareRequestURI checks that the request URI the plugin is asked to
// authorize spells the path the router matched, so that percent-encoding
// cannot hide the endpoint being called.
func TestMiddlewareRequestURI(t *testing.T) {
	tests := []struct {
		doc      string
		target   string
		expected string
	}{
		{
			doc:      "unencoded path",
			target:   "/v1.51/containers/create",
			expected: "/v1.51/containers/create",
		},
		{
			doc:      "encoded path",
			target:   "/v1.51/containers/%63reate",
			expected: "/v1.51/containers/create",
		},
		{
			doc:      "encoded path with query",
			target:   "/v1.51/containers/%63%72%65%61%74%65?name=foo",
			expected: "/v1.51/containers/create?name=foo",
		},
		{
			doc:      "encoded delimiter is kept encoded",
			target:   "/v1.51/containers/foo%3Fbar/json",
			expected: "/v1.51/containers/foo%3Fbar/json",
		},
	}

	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			var pluginGetter plugingetter.PluginGetter
			m := NewMiddleware(nil, pluginGetter)
			plugin := &recordingPlugin{}
			setAuthzPlugins(m, []Plugin{plugin})

			var handled bool
			handler := m.WrapHandler(func(ctx context.Context, w http.ResponseWriter, r *http.Request, vars map[string]string) error {
				handled = true
				return nil
			})

			req := httptest.NewRequest(http.MethodPost, tc.target, http.NoBody)
			err := handler(t.Context(), httptest.NewRecorder(), req, map[string]string{})
			assert.NilError(t, err)
			assert.Assert(t, handled)
			assert.Assert(t, plugin.request != nil)
			assert.Check(t, is.Equal(plugin.request.RequestURI, tc.expected))
		})
	}
}
