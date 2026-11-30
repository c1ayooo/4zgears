package gogo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	gogopkg "github.com/chainreactors/gogo/v2/pkg"
	sdkfingers "github.com/chainreactors/sdk/fingers"
	"github.com/chainreactors/sdk/pkg/provider"
)

const (
	reapplyMarker = "reapply-marker-3a6f"
	reapplyName   = "reapply-finger"
	reapplyYAML   = "- name: " + reapplyName + "\n  rule:\n    - regexps:\n        body:\n          - " + reapplyMarker + "\n"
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
