package gogo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	gogopkg "github.com/chainreactors/gogo/v2/pkg"
	sdkfingers "github.com/chainreactors/sdk/fingers"
	sdkneutron "github.com/chainreactors/sdk/neutron"
	"github.com/chainreactors/sdk/pkg/provider"
)

const (
	reapplyMarker = "reapply-marker-3a6f"
	reapplyName   = "reapply-finger"
	reapplyYAML   = "- name: " + reapplyName + "\n  rule:\n    - regexps:\n        body:\n          - " + reapplyMarker + "\n"

	reapplyPocID   = "reapply-neutron-poc"
	reapplyPocYAML = "id: " + reapplyPocID + "\ninfo:\n  name: reapply neutron poc\n  severity: info\n  tags: http\nhttp:\n  - method: GET\n    path:\n      - \"{{BaseURL}}/reapply\"\n    matchers:\n      - type: status\n        status:\n          - 200\n"
)

// Reload replaces the implementation inside the sdk engine; the scan path
// reads the package-level one. After ReapplyFingers the global is the current
// implementation and matches what the reload added.
func TestReapplyFingersTakesTheReloadedImplementation(t *testing.T) {
	fingersEngine, err := sdkfingers.NewEngine(sdkfingers.NewConfig().WithProvider(provider.NewEmbedProvider()))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := NewEngine(NewConfig().WithFingersEngine(fingersEngine))
	if err != nil {
		t.Fatal(err)
	}
	before := gogopkg.FingerEngine
	path := filepath.Join(t.TempDir(), "reapply.yaml")
	if err := os.WriteFile(path, []byte(reapplyYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fingersEngine.AddFingersFile(path); err != nil {
		t.Fatal(err)
	}
	if err := fingersEngine.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	current, err := fingersEngine.GetFingersEngine()
	if err != nil {
		t.Fatal(err)
	}
	if current == before {
		t.Fatal("Reload did not build a new implementation; the test cannot show the difference")
	}
	if err := engine.ReapplyFingers(); err != nil {
		t.Fatal(err)
	}
	if gogopkg.FingerEngine != current {
		t.Fatal("the scan path still holds the implementation the engine started with")
	}
	// A raw response, because HTTPMatch reads the body out of one.
	response := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n<html><body>" + reapplyMarker + "</body></html>"
	frameworks, _ := gogopkg.FingerEngine.HTTPMatch([]byte(response), "")
	if frameworks[reapplyName] == nil {
		t.Fatalf("the reapplied implementation does not match %s: %v", reapplyName, frameworks)
	}
}

// An engine without an injected fingers engine reports it rather than leaving
// the scan path on whatever implementation was there before.
func TestReapplyFingersWithoutAnInjectedEngine(t *testing.T) {
	engine, err := NewEngine(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if engine.ReapplyFingers() == nil {
		t.Fatal("ReapplyFingers reported success without an injected fingers engine")
	}
}

// A POC added to the sdk neutron engine reaches the exploit path after
// ReapplyNeutron: the template map and the chain executor are rebuilt from what
// the engine holds now, not from the copy Init made.
func TestReapplyNeutronTakesTheReloadedTemplates(t *testing.T) {
	neutronEngine, err := sdkneutron.NewEngine(sdkneutron.NewConfig().WithProvider(provider.NewEmbedProvider()))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := NewEngine(NewConfig().WithNeutronEngine(neutronEngine))
	if err != nil {
		t.Fatal(err)
	}
	for _, tpl := range gogopkg.TemplateMap["http"] {
		if tpl != nil && tpl.Id == reapplyPocID {
			t.Fatal("the exploit path already knows the POC before it was added")
		}
	}
	path := filepath.Join(t.TempDir(), "poc.yaml")
	if err := os.WriteFile(path, []byte(reapplyPocYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := neutronEngine.AddPocsFile(path); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReapplyNeutron(); err != nil {
		t.Fatal(err)
	}
	if !gogopkg.ChainExec.Has(reapplyPocID) {
		t.Fatal("the exploit path does not know the POC the engine now holds")
	}
	found := false
	for _, tpl := range gogopkg.TemplateMap["http"] {
		if tpl != nil && tpl.Id == reapplyPocID {
			found = true
		}
	}
	if !found {
		t.Fatalf("the exploit path does not select %s for an HTTP target", reapplyPocID)
	}
}

// An engine emptied by the caller is applied as empty: the exploit path must
// not keep running templates the engine no longer holds.
func TestReapplyNeutronAppliesAnEmptiedSet(t *testing.T) {
	neutronEngine, err := sdkneutron.NewEngine(sdkneutron.NewConfig().WithProvider(provider.NewEmbedProvider()))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := NewEngine(NewConfig().WithNeutronEngine(neutronEngine))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "poc.yaml")
	if err := os.WriteFile(path, []byte(reapplyPocYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := neutronEngine.AddPocsFile(path); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReapplyNeutron(); err != nil {
		t.Fatal(err)
	}
	if !gogopkg.ChainExec.Has(reapplyPocID) {
		t.Fatal("the exploit path does not know the POC before it is removed")
	}
	if err := neutronEngine.RemovePocs(reapplyPocID); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReapplyNeutron(); err != nil {
		t.Fatal(err)
	}
	if len(gogopkg.TemplateMap) != 0 {
		t.Fatalf("the exploit path still selects from %d keys after the engine was emptied", len(gogopkg.TemplateMap))
	}
	if len(gogopkg.ChainExec.Entrypoints()) != 0 {
		t.Fatal("the exploit path still walks templates after the engine was emptied")
	}
}

// An engine without an injected neutron engine reports it rather than leaving
// the exploit path on whatever templates were there before.
func TestReapplyNeutronWithoutAnInjectedEngine(t *testing.T) {
	engine, err := NewEngine(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if engine.ReapplyNeutron() == nil {
		t.Fatal("ReapplyNeutron reported success without an injected neutron engine")
	}
}

// Removing every finger from the sdk engine and reloading applies an empty set
// to the scan path: gogo must stop matching the name it matched before, just
// as ReapplyNeutron stops selecting templates after the POC set is emptied.
func TestReapplyFingersAppliesAnEmptiedSet(t *testing.T) {
	fingersEngine, err := sdkfingers.NewEngine(sdkfingers.NewConfig().WithProvider(provider.NewEmbedProvider()))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := NewEngine(NewConfig().WithFingersEngine(fingersEngine))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "reapply.yaml")
	if err := os.WriteFile(path, []byte(reapplyYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fingersEngine.AddFingersFile(path); err != nil {
		t.Fatal(err)
	}
	if err := fingersEngine.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReapplyFingers(); err != nil {
		t.Fatalf("ReapplyFingers after the add: %v", err)
	}
	response := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n<html><body>" + reapplyMarker + "</body></html>"
	if frameworks, _ := gogopkg.FingerEngine.HTTPMatch([]byte(response), ""); frameworks[reapplyName] == nil {
		t.Fatalf("the scan path does not match %s before the removal", reapplyName)
	}

	if err := fingersEngine.RemoveFingers(reapplyName); err != nil {
		t.Fatal(err)
	}
	if err := fingersEngine.Reload(context.Background()); err != nil {
		t.Fatalf("reload after the removal: %v", err)
	}
	if err := engine.ReapplyFingers(); err != nil {
		t.Fatalf("ReapplyFingers after the removal: %v", err)
	}
	if frameworks, _ := gogopkg.FingerEngine.HTTPMatch([]byte(response), ""); frameworks[reapplyName] != nil {
		t.Fatalf("the scan path still matches %s after the finger was removed", reapplyName)
	}
}
