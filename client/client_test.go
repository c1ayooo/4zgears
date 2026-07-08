package client

import (
	"testing"

	"github.com/chainreactors/sdk/pkg/association"
	"github.com/chainreactors/sdk/pkg/types"
)

type fakeEngine struct {
	name   string
	closed bool
}

func (e *fakeEngine) Name() string { return e.name }

func (e *fakeEngine) Execute(ctx types.Context, task types.Task) (<-chan types.Result, error) {
	ch := make(chan types.Result)
	close(ch)
	return ch, nil
}

func (e *fakeEngine) Close() error {
	e.closed = true
	return nil
}

func init() {
	Register("fake", func(c *Client, raw any) (types.Engine, error) {
		return &fakeEngine{name: "fake"}, nil
	})
	Register("fake-fingers", func(c *Client, raw any) (types.Engine, error) {
		if _, err := c.Fingers(); err != nil {
			return nil, err
		}
		return &fakeEngine{name: "fake-fingers"}, nil
	})
	Register("fake-config", func(c *Client, raw any) (types.Engine, error) {
		name, _ := raw.(string)
		return &fakeEngine{name: name}, nil
	})
}

func TestNewWithoutOptions(t *testing.T) {
	c := New()
	defer c.Close()

	if len(c.opts.providers) != 0 {
		t.Fatal("expected empty providers with no options")
	}
}

func TestClientEnginesAreTypeSafeAndCached(t *testing.T) {
	c := New()
	defer c.Close()

	fingers1, err := c.Fingers()
	if err != nil {
		t.Fatalf("get fingers engine: %v", err)
	}
	fingers2, err := c.Fingers()
	if err != nil {
		t.Fatalf("get fingers engine again: %v", err)
	}
	if fingers1 != fingers2 {
		t.Fatal("expected Fingers() to return cached engine")
	}

	neutronEngine, err := c.Neutron()
	if err != nil {
		t.Fatalf("get neutron engine: %v", err)
	}
	if neutronEngine.Name() != "neutron" {
		t.Fatalf("unexpected neutron engine name: %s", neutronEngine.Name())
	}

	extension1, err := c.Engine("fake")
	if err != nil {
		t.Fatalf("get fake engine: %v", err)
	}
	extension2, err := c.Engine("fake")
	if err != nil {
		t.Fatalf("get fake engine again: %v", err)
	}
	if extension1 != extension2 {
		t.Fatal("expected Engine() to return cached extension engine")
	}
}

func TestRegisteredEngineResolvesDependencies(t *testing.T) {
	c := New()
	defer c.Close()

	if c.fingers.isLoaded() || c.neutron.isLoaded() {
		t.Fatal("engines should not be loaded before first access")
	}

	_, err := c.Engine("fake-fingers")
	if err != nil {
		t.Fatalf("get fake-fingers engine: %v", err)
	}

	c.mu.Lock()
	hasFinger := c.fingers.isLoaded()
	c.mu.Unlock()

	if !hasFinger {
		t.Fatal("expected fingers engine to be created as registered engine dependency")
	}
}

func TestCloseResetsEngines(t *testing.T) {
	c := New()

	_, _ = c.Fingers()
	_, _ = c.Engine("fake")
	if err := c.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	c.mu.Lock()
	isReset := !c.fingers.isLoaded()
	c.mu.Unlock()

	if !isReset {
		t.Fatal("expected engines to be reset after Close")
	}
	if len(c.engines) != 0 {
		t.Fatal("expected extension engines to be reset after Close")
	}
}

func TestIndexDisabledByDefault(t *testing.T) {
	c := New()
	defer c.Close()

	idx, err := c.Index()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != nil {
		t.Fatal("expected nil index when WithIndex not set")
	}
}

func TestIndexEnabledWithOption(t *testing.T) {
	c := New(WithIndex(nil))
	defer c.Close()

	idx, err := c.Index()
	if err != nil {
		t.Fatalf("get index: %v", err)
	}
	if idx == nil {
		t.Fatal("expected non-nil index when WithIndex is set")
	}

	c.mu.Lock()
	hasFinger := c.fingers.isLoaded()
	hasNeutron := c.neutron.isLoaded()
	c.mu.Unlock()

	if !hasFinger {
		t.Fatal("expected fingers to be created as index dependency")
	}
	if !hasNeutron {
		t.Fatal("expected neutron to be created as index dependency")
	}
}

func TestIndexCached(t *testing.T) {
	c := New(WithIndex(nil))
	defer c.Close()

	idx1, _ := c.Index()
	idx2, _ := c.Index()

	if idx1 != idx2 {
		t.Fatal("expected Index() to return the same cached instance")
	}
}

func TestIndexAndRegisteredEnginesAreIndependent(t *testing.T) {
	c := New(WithIndex(nil))
	defer c.Close()

	idx, _ := c.Index()
	if idx == nil {
		t.Fatal("expected client index to be built")
	}

	_, err := c.Engine("fake")
	if err != nil {
		t.Fatalf("get fake engine: %v", err)
	}

	idx2, _ := c.Index()
	if idx2 != idx {
		t.Fatal("expected client index to remain the same after Gogo init")
	}
}

func TestLookupWithoutIndex(t *testing.T) {
	c := New()
	defer c.Close()

	_, err := c.Lookup(association.NewQuery().WithFingers("test"))
	if err == nil {
		t.Fatal("expected error when index is not enabled")
	}
}

func TestLookupByFinger(t *testing.T) {
	c := New(WithIndex(nil))
	defer c.Close()

	result, err := c.LookupByFinger("nonexistent")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestLookupByCVE(t *testing.T) {
	c := New(WithIndex(nil))
	defer c.Close()

	result, err := c.LookupByCVE("CVE-9999-0001")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestLoadByName(t *testing.T) {
	c := New()
	defer c.Close()

	if c.fingers.isLoaded() {
		t.Fatal("fingers should not be loaded before Load")
	}

	if err := c.Load("fingers"); err != nil {
		t.Fatalf("load fingers: %v", err)
	}

	if !c.fingers.isLoaded() {
		t.Fatal("fingers should be loaded after Load")
	}
}

func TestLoadRegisteredEngineConfig(t *testing.T) {
	c := New(WithEngineConfig("fake-config", "configured"))
	defer c.Close()

	if err := c.Load(); err != nil {
		t.Fatalf("load configured engines: %v", err)
	}

	eng, err := c.Engine("fake-config")
	if err != nil {
		t.Fatalf("get configured engine: %v", err)
	}
	if eng.Name() != "configured" {
		t.Fatalf("unexpected configured engine name: %s", eng.Name())
	}
}

func TestLoadUnknownEngine(t *testing.T) {
	c := New()
	defer c.Close()

	if err := c.Load("nonexistent"); err == nil {
		t.Fatal("expected error for unknown engine name")
	}
}
