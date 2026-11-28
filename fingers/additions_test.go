package fingers

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/chainreactors/sdk/pkg/provider"
	"github.com/chainreactors/sdk/pkg/types"
)

func fingerNamed(name, marker string) string {
	return "- name: " + name + "\n  rule:\n    - regexps:\n        body:\n          - " + marker + "\n"
}

func loadFingers(t *testing.T, body string) types.Fingers {
	t.Helper()
	path := filepath.Join(t.TempDir(), "finger.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	fingers, _, err := provider.NewFileProvider(path, "").Fingers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return fingers
}

func engineWith(t *testing.T, body string) *Engine {
	t.Helper()
	engine, err := NewEngineWithFingers((FullFingers{}).Merge(loadFingers(t, body), nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })
	return engine
}

// runningHTTP counts what the running engine matches with; Count and Fingers
// read the configuration.
func runningHTTP(engine *Engine) int {
	impl, err := engine.GetFingersEngine()
	if err != nil || impl == nil {
		return -1
	}
	return len(impl.HTTPFingers)
}

func TestRemoveFingersDropsNamesFromTheConfiguration(t *testing.T) {
	engine := engineWith(t, fingerNamed("probe-a", "a")+fingerNamed("probe-b", "b"))
	if err := engine.RemoveFingers(" probe-a ", "not-loaded"); err != nil {
		t.Fatalf("RemoveFingers: %v", err)
	}
	if engine.config.FullFingers.Len() != 1 {
		t.Fatalf("the configuration keeps %d fingerprints, want 1", engine.config.FullFingers.Len())
	}
	// The running engine changes on Reload only, the same as after AddFingers.
	if got := runningHTTP(engine); got != 2 {
		t.Fatalf("the running engine rebuilt before Reload: %d fingerprints", got)
	}
	if err := engine.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := runningHTTP(engine); got != 1 {
		t.Fatalf("running fingerprints after Reload = %d, want 1", got)
	}
}

func TestARemovedFingerCanComeBackUnderTheSameName(t *testing.T) {
	engine := engineWith(t, fingerNamed("probe", "first"))
	if err := engine.RemoveFingers("probe"); err != nil {
		t.Fatal(err)
	}
	// Added before the reload: reloading an empty configuration would ask
	// the data providers again.
	if err := engine.AddFingers(loadFingers(t, fingerNamed("probe", "second"))); err != nil {
		t.Fatal(err)
	}
	if err := engine.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if engine.Count() != 1 || engine.config.FullFingers.Fingers()[0].Name != "probe" {
		t.Fatalf("fingerprints after the rewrite = %d", engine.Count())
	}
}
