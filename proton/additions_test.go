package proton

import (
	"strings"
	"testing"

	"github.com/chainreactors/proton/proton/file"
)

func instanceTemplateDoc(id, name, marker string) []byte {
	return []byte("id: " + id + "\n" +
		"info:\n  name: " + name + "\n  severity: info\n  tags: keys\n" +
		"file:\n  - extensions:\n      - all\n" +
		"    matchers:\n      - type: word\n        words:\n          - " + marker + "\n")
}

func resourceProvider(keys, spray, exts, dirs []byte) func(string) []byte {
	return func(name string) []byte {
		switch name {
		case "found_keys":
			return keys
		case "found_spray":
			return spray
		case "found_filter_ext":
			return exts
		case "found_filter_dir":
			return dirs
		}
		return nil
	}
}

func ruleIDs(rules []Rule) map[string]string {
	ids := make(map[string]string, len(rules))
	for _, rule := range rules {
		ids[rule.ID] = rule.Name
	}
	return ids
}

// The template layer is what the rule brick writes: an instance template is
// visible to the next Load, an instance id covers the built-in of the same id,
// removing it puts the built-in back, and the CLI tag/id filter still applies.
func TestInstanceTemplatesCoverRestoreAndFilter(t *testing.T) {
	t.Cleanup(func() {
		SetInstanceTemplates(CategoryKeys, nil)
		SetInstanceTemplates(CategorySpray, nil)
	})
	provider := resourceProvider(
		[]byte("- id: builtin-key\n  info:\n    name: Builtin Key\n    severity: info\n    tags: keys\n  file:\n    - extensions:\n        - all\n      matchers:\n        - type: word\n          words:\n            - builtin-marker\n"),
		[]byte("- id: builtin-spray\n  info:\n    name: Builtin Spray\n    severity: info\n    tags: spray\n  file:\n    - extensions:\n        - all\n      matchers:\n        - type: word\n          words:\n            - spray-marker\n"),
		nil, nil,
	)

	load := func(categories ...string) []Rule {
		t.Helper()
		cfg := NewConfig().WithCategories(categories...).WithResourceProvider(provider)
		rules, err := cfg.Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		return rules
	}

	if got := ruleIDs(load("keys")); got["builtin-key"] != "Builtin Key" {
		t.Fatalf("the built-in key template is missing: %v", got)
	}

	if err := AddInstanceTemplate(CategoryKeys, "hot-key", instanceTemplateDoc("hot-key", "Hot Key", "hot-marker")); err != nil {
		t.Fatalf("AddInstanceTemplate: %v", err)
	}
	if got := ruleIDs(load("keys")); got["hot-key"] != "Hot Key" {
		t.Fatalf("the instance template did not load: %v", got)
	}
	if got := ruleIDs(load("spray")); got["hot-key"] != "" {
		t.Fatalf("the keys instance template leaked into the spray category: %v", got)
	}

	if err := AddInstanceTemplate(CategoryKeys, "builtin-key", instanceTemplateDoc("builtin-key", "Instance Key", "hot-marker")); err != nil {
		t.Fatalf("AddInstanceTemplate(override): %v", err)
	}
	if got := ruleIDs(load("keys")); got["builtin-key"] != "Instance Key" {
		t.Fatalf("the instance id did not cover the built-in: %v", got)
	}

	RemoveInstanceTemplate(CategoryKeys, "builtin-key")
	if got := ruleIDs(load("keys")); got["builtin-key"] != "Builtin Key" {
		t.Fatalf("the built-in did not come back: %v", got)
	}

	// The CLI id filter applies to instance templates too.
	cfg := NewConfig().WithCategories("keys").WithResourceProvider(provider).WithIDs("hot-key")
	rules, err := cfg.Load()
	if err != nil {
		t.Fatalf("Load with an id filter: %v", err)
	}
	if got := ruleIDs(rules); len(got) != 1 || got["hot-key"] != "Hot Key" {
		t.Fatalf("the id filter did not select only the instance template: %v", got)
	}

	SetInstanceTemplates(CategoryKeys, map[string][]byte{
		"one": instanceTemplateDoc("one", "One", "one-marker"),
		"two": instanceTemplateDoc("two", "Two", "two-marker"),
	})
	SetInstanceTemplates(CategoryKeys, map[string][]byte{
		"one": instanceTemplateDoc("one", "One Again", "one-marker"),
	})
	got := ruleIDs(load("keys"))
	if got["one"] != "One Again" || got["two"] != "" {
		t.Fatalf("whole-layer replacement = %v", got)
	}
	if _, ok := InstanceTemplates(CategoryKeys)["two"]; ok {
		t.Fatal("two survived the whole-layer replacement")
	}
}

// The filter layer is what makes found_filter_ext/found_filter_dir live: the
// built-in lists from the resource bytes are installed, and an instance entry
// added afterwards is visible on the next ApplyFileFilters.
func TestInstanceFiltersCoverRestore(t *testing.T) {
	t.Cleanup(func() {
		SetInstanceFilterExts(nil)
		SetInstanceFilterDirs(nil)
	})
	provider := resourceProvider(nil, nil,
		[]byte("always:\n  - .png\nexecutable:\n  - .exe\narchive:\n  - .zip\ndocument:\n  - .pdf\nmisc:\n  - .lock\n"),
		[]byte("skip:\n  - node_modules\n  - vendor\n"),
	)
	if err := ApplyFileFilters(provider); err != nil {
		t.Fatalf("ApplyFileFilters: %v", err)
	}
	if !file.ShouldDenyExt(".png") || !file.ShouldSkipDir("node_modules") {
		t.Fatal("the built-in filter bytes were not installed")
	}
	if file.ShouldDenyExt(".hottmp") || file.ShouldSkipDir("hotdir") {
		t.Fatal("an instance filter is active before it was added")
	}

	AddInstanceFilterExt("HOTTMP")
	AddInstanceFilterDir("hotdir/")
	if err := ApplyFileFilters(provider); err != nil {
		t.Fatalf("ApplyFileFilters after an instance entry: %v", err)
	}
	if !file.ShouldDenyExt(".hottmp") {
		t.Fatal("the instance extension filter did not take effect")
	}
	if !file.ShouldSkipDir("hotdir") {
		t.Fatal("the instance directory filter did not take effect")
	}

	RemoveInstanceFilterExt(".hottmp")
	RemoveInstanceFilterDir("hotdir")
	if err := ApplyFileFilters(provider); err != nil {
		t.Fatalf("ApplyFileFilters after removal: %v", err)
	}
	if file.ShouldDenyExt(".hottmp") || file.ShouldSkipDir("hotdir") {
		t.Fatal("a removed instance filter is still active")
	}

	SetInstanceFilterExts([]string{".one", "two"})
	SetInstanceFilterDirs([]string{"one-dir", "two-dir"})
	if got := InstanceFilterExts(); strings.Join(got, ",") != ".one,.two" {
		t.Fatalf("InstanceFilterExts() = %v", got)
	}
	if got := InstanceFilterDirs(); strings.Join(got, ",") != "one-dir,two-dir" {
		t.Fatalf("InstanceFilterDirs() = %v", got)
	}
	SetInstanceFilterExts(nil)
	SetInstanceFilterDirs(nil)
	if err := ApplyFileFilters(provider); err != nil {
		t.Fatalf("ApplyFileFilters after a whole-layer reset: %v", err)
	}
	if file.ShouldDenyExt(".one") || file.ShouldSkipDir("one-dir") {
		t.Fatal("a reset instance filter is still active")
	}

	if err := ApplyFileFilters(resourceProvider(nil, nil, []byte("always: [\n"), nil)); err == nil {
		t.Fatal("ApplyFileFilters accepted malformed found_filter_ext")
	}
	if err := ApplyFileFilters(nil); err != nil {
		t.Fatalf("ApplyFileFilters(nil) = %v", err)
	}
}
