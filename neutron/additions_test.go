package neutron

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/chainreactors/sdk/pkg/provider"
	"github.com/chainreactors/sdk/pkg/types"
)

// templateWithID is the smallest template that compiles: one with only an id
// and an info block is dropped by compileTemplates.
func templateWithID(id, name string) string {
	return "id: " + id + "\ninfo:\n  name: " + name + "\n  severity: info\nhttp:\n  - method: GET\n    path:\n      - \"{{BaseURL}}/\"\n    matchers:\n      - type: status\n        status:\n          - 200\n"
}

func loadPOCs(t *testing.T, body string) []*types.Template {
	t.Helper()
	path := filepath.Join(t.TempDir(), "poc.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	pocs, err := provider.NewFileProvider("", path).POCs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return pocs
}

// loadedEngine is an engine holding one template per body.
func loadedEngine(t *testing.T, bodies ...string) *Engine {
	t.Helper()
	engine, err := NewEngine(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })
	for _, body := range bodies {
		if err := engine.AddPocs(loadPOCs(t, body)); err != nil {
			t.Fatal(err)
		}
	}
	return engine
}

func ids(engine *Engine) []string {
	var out []string
	for _, tpl := range engine.Get() {
		out = append(out, tpl.Id)
	}
	return out
}

func TestRemovePocsTakesTemplatesOutOfTheRunningSet(t *testing.T) {
	engine := loadedEngine(t, templateWithID("probe-a", "a"), templateWithID("probe-b", "b"))
	// The id is matched without case or surrounding space, and an id the
	// engine does not hold is not an error.
	if err := engine.RemovePocs(" PROBE-A ", "not-loaded"); err != nil {
		t.Fatalf("RemovePocs: %v", err)
	}
	if got := ids(engine); len(got) != 1 || got[0] != "probe-b" {
		t.Fatalf("templates after the removal = %v, want [probe-b]", got)
	}
	if engine.config.Templates.Len() != 1 {
		t.Fatalf("the configuration keeps %d templates, want 1", engine.config.Templates.Len())
	}
}

func TestARewriteIsRemoveThenAdd(t *testing.T) {
	engine := loadedEngine(t, templateWithID("probe-poc", "first version"))
	if err := engine.RemovePocs("probe-poc"); err != nil {
		t.Fatal(err)
	}
	if err := engine.AddPocs(loadPOCs(t, templateWithID("probe-poc", "second version"))); err != nil {
		t.Fatal(err)
	}
	got := engine.Get()
	if len(got) != 1 || got[0].Id != "probe-poc" || got[0].Info.Name != "second version" {
		t.Fatalf("templates after the rewrite = %+v", got)
	}
}
