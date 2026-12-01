package zombie

import (
	"context"
	"errors"
	"testing"

	zombiepkg "github.com/chainreactors/zombie/pkg"
)

// ReloadRules is the typed entry point the rule brick calls after a rule
// change; it must actually reload the library's rule globals, not just return
// nil.
func TestReloadRulesReloadsTheRuleGlobals(t *testing.T) {
	engine, err := NewEngine(nil)
	if err != nil {
		t.Fatal(err)
	}
	zombiepkg.AddInstanceRule("reload-rules-test", "u")
	t.Cleanup(func() { zombiepkg.RemoveInstanceRule("reload-rules-test") })
	if err := engine.ReloadRules(context.Background()); err != nil {
		t.Fatalf("ReloadRules: %v", err)
	}
	if _, ok := zombiepkg.Rules["reload-rules-test"]; !ok {
		t.Fatalf("the library's rule table does not hold the instance rule after the reload: %v", zombiepkg.Rules)
	}
}

// A library load failure comes back unchanged: the brick decides what to do
// with it, and a typed method must not swallow or reword it.
func TestReloadRulesReturnsTheLoadErrorAsIs(t *testing.T) {
	engine, err := NewEngine(nil)
	if err != nil {
		t.Fatal(err)
	}
	zombiepkg.SetResourceProvider(func(string) []byte { return []byte("not: [a valid yaml") })
	t.Cleanup(func() { zombiepkg.SetResourceProvider(nil) })

	want := zombiepkg.Load()
	if want == nil {
		t.Fatal("the failing provider did not make the library load fail")
	}
	got := engine.ReloadRules(context.Background())
	if got == nil {
		t.Fatal("ReloadRules reported success while the library load failed")
	}
	if got.Error() != want.Error() {
		t.Fatalf("ReloadRules error = %q, want the library's own %q", got, want)
	}
}

// A cancelled context is reported before the load runs.
func TestReloadRulesHonorsACancelledContext(t *testing.T) {
	engine, err := NewEngine(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := engine.ReloadRules(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReloadRules on a cancelled context = %v, want context.Canceled", err)
	}
}
