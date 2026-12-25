package plugin

import (
	"sync"
	"testing"

	"github.com/moby/moby/api/types/plugin"
	v2 "github.com/moby/moby/v2/daemon/pkg/plugin/v2"
	"github.com/moby/moby/v2/pkg/plugingetter"
	"gotest.tools/v3/assert"
)

func TestSetStateConcurrentIsEnabled(t *testing.T) {
	s := NewStore()
	p := &v2.Plugin{}
	assert.NilError(t, s.Add(p))

	var wg sync.WaitGroup
	wg.Go(func() { s.SetState(p, true) })
	// Either value is valid here. The race detector checks the concurrent read.
	p.IsEnabled()
	wg.Wait()

	assert.Assert(t, p.IsEnabled())
}

func TestFilterByCapNeg(t *testing.T) {
	p := v2.Plugin{PluginObj: plugin.Plugin{Name: "test:latest"}}
	iType := plugin.CapabilityID{Capability: "volumedriver", Prefix: "docker", Version: "1.0"}
	i := plugin.Interface{Socket: "plugins.sock", Types: []plugin.CapabilityID{iType}}
	p.PluginObj.Config.Interface = i

	_, err := p.FilterByCap("foobar")
	if err == nil {
		t.Fatalf("expected inadequate error, got %v", err)
	}
}

func TestFilterByCapPos(t *testing.T) {
	p := v2.Plugin{PluginObj: plugin.Plugin{Name: "test:latest"}}

	iType := plugin.CapabilityID{Capability: "volumedriver", Prefix: "docker", Version: "1.0"}
	i := plugin.Interface{Socket: "plugins.sock", Types: []plugin.CapabilityID{iType}}
	p.PluginObj.Config.Interface = i

	_, err := p.FilterByCap("volumedriver")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestStoreGetPluginNotMatchCapRefs(t *testing.T) {
	s := NewStore()
	p := v2.Plugin{PluginObj: plugin.Plugin{Name: "test:latest"}}

	iType := plugin.CapabilityID{Capability: "whatever", Prefix: "docker", Version: "1.0"}
	i := plugin.Interface{Socket: "plugins.sock", Types: []plugin.CapabilityID{iType}}
	p.PluginObj.Config.Interface = i

	if err := s.Add(&p); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Get("test", "volumedriver", plugingetter.Acquire); err == nil {
		t.Fatal("expected error when getting plugin that doesn't match the passed in capability")
	}

	if refs := p.GetRefCount(); refs != 0 {
		t.Fatalf("reference count should be 0, got: %d", refs)
	}

	p.PluginObj.Enabled = true
	if _, err := s.Get("test", "volumedriver", plugingetter.Acquire); err == nil {
		t.Fatal("expected error when getting plugin that doesn't match the passed in capability")
	}

	if refs := p.GetRefCount(); refs != 0 {
		t.Fatalf("reference count should be 0, got: %d", refs)
	}
}
