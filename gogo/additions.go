package gogo

import (
	"fmt"

	"github.com/chainreactors/gogo/v2/pkg"
)

// ReapplyFingers makes the scan path read the fingerprint implementation its
// injected fingers engine holds now. Init records that implementation once, in
// the gogo package global the scanners match with; Reload builds a new one
// inside the sdk engine, so a caller that adds, removes or rewrites
// fingerprints has to ask for this after every reload — otherwise the node
// keeps matching the set it started with.
func (e *Engine) ReapplyFingers() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.fingersEngine == nil {
		return fmt.Errorf("no fingers engine is injected")
	}
	if !e.applyInjectedFingers() {
		return fmt.Errorf("the injected fingers engine has no native implementation")
	}
	return nil
}

// ReapplyNeutron makes the exploit scan read the templates its injected neutron
// engine holds now. Init copies those templates once into the gogo package
// globals the exploit path selects from and walks (the template map and the
// chain executor); adding, removing or rewriting a POC changes the sdk engine
// in place, so a caller has to ask for this after every change — otherwise the
// node keeps exploiting with the set it started with. An empty set is applied
// as empty: a caller that removed everything must not leave the old templates
// running. Both globals are built first and assigned together, so a reader
// never sees the new template map next to the old executor; Init's
// applyInjectedNeutron installs the same pair in the same order.
func (e *Engine) ReapplyNeutron() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.neutronEngine == nil {
		return fmt.Errorf("no neutron engine is injected")
	}
	templates := e.neutronEngine.Get()
	templateMap := buildTemplateMap(templates)
	chainExec := buildChainExecutor(templates)
	pkg.TemplateMap = templateMap
	pkg.ChainExec = chainExec
	return nil
}

// LoadExtractors loads the extract presets into the package globals the
// --extract flag resolves preset names from. Init never does it (the sdk
// installs a no-op resource loader), so without this a preset name is compiled
// as a regular expression and the call extracts nothing. -P extract still
// reloads them on demand.
func (e *Engine) LoadExtractors() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.resourceProvider == nil {
		return fmt.Errorf("no resource provider is installed")
	}
	return pkg.LoadExtractor()
}
