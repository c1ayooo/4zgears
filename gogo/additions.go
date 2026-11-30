package gogo

import "fmt"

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
