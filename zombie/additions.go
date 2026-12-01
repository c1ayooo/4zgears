package zombie

import (
	"context"
	"fmt"

	fingersLib "github.com/chainreactors/fingers/fingers"
	templates "github.com/chainreactors/neutron/templates"
	sdkfingers "github.com/chainreactors/sdk/fingers"
	sdkneutron "github.com/chainreactors/sdk/neutron"
	zombiepkg "github.com/chainreactors/zombie/pkg"
)

// InstallLiveSources makes the library read the caller's running engines on
// every pkg.Load(): the native fingerprint implementation the sdk fingers
// engine holds now (service recognition) and the info.zombie templates the sdk
// neutron engine holds now (brute plugins). Without them the library rebuilds
// both from the resource bytes, so a rule added to an engine after startup
// never reaches zombie. A nil engine leaves that source as it was.
func (e *Engine) InstallLiveSources(fingers *sdkfingers.Engine, neutron *sdkneutron.Engine) error {
	if e == nil {
		return fmt.Errorf("nil zombie engine")
	}
	if fingers == nil && neutron == nil {
		return fmt.Errorf("no fingers or neutron engine to read from")
	}
	if fingers != nil {
		zombiepkg.SetLiveFingers(func() *fingersLib.FingersEngine {
			impl, err := fingers.GetFingersEngine()
			if err != nil {
				return nil
			}
			return impl
		})
	}
	if neutron != nil {
		zombiepkg.SetLiveTemplates(func() []*templates.Template {
			var live []*templates.Template
			for _, template := range neutron.Get() {
				if template != nil && template.Info.Zombie != "" {
					live = append(live, template)
				}
			}
			return live
		})
	}
	return nil
}

// ReloadRules reloads the library's rule globals (ports, keywords, rules,
// templates and fingerprints) from the live sources installed by
// InstallLiveSources, or from the resource provider when none is installed.
// The rule brick calls this after handing a changed rule set to the sdk
// engines; it is the typed entry point that replaces a direct call to the
// library's loader. The load errors are returned unchanged.
func (e *Engine) ReloadRules(ctx context.Context) error {
	if e == nil {
		return fmt.Errorf("nil zombie engine")
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return zombiepkg.Load()
}
