package fingers

import (
	"context"
	"fmt"
	"strings"

	"github.com/chainreactors/sdk/pkg/provider"
	"github.com/chainreactors/sdk/pkg/types"
)

// AddFingers adds fingerprints to the current engine and rebuilds it.
func (e *Engine) AddFingers(fingers types.Fingers) error {
	if len(fingers) == 0 {
		return fmt.Errorf("fingers cannot be empty")
	}
	if e.config == nil {
		e.config = NewConfig()
	}

	if e.engine == nil {
		engine, err := buildEngineFromFingers(e.config.FullFingers.Fingers(), e.config.FullFingers.Aliases(), e.config.MatchDetail)
		if err != nil {
			return err
		}
		e.aliases = e.config.FullFingers.Aliases()
		e.engine = engine
	}

	fingersEngineImpl, err := e.GetFingersEngine()
	if err != nil {
		return err
	}
	if fingersEngineImpl == nil {
		return fmt.Errorf("fingers engine is not initialized")
	}

	if err := fingersEngineImpl.Append(fingers); err != nil {
		return err
	}
	e.config.FullFingers = e.config.FullFingers.Merge(fingers, nil)
	return nil
}

// AddFingersFile loads fingerprints from a yaml file or directory and adds them.
func (e *Engine) AddFingersFile(path string) error {
	p := provider.NewFileProvider(path, "")
	fingers, _, err := p.Fingers(context.Background())
	if err != nil {
		return err
	}
	return e.AddFingers(fingers)
}

// RemoveFingers drops the fingerprints with the given names from the engine's
// configuration. The running engine is not rebuilt here: Reload applies the
// configuration, the same way it does after AddFingers. A name the engine
// does not hold is not an error.
func (e *Engine) RemoveFingers(names ...string) error {
	if e == nil || e.config == nil {
		return fmt.Errorf("engine is not configured")
	}
	drop := make(map[string]bool, len(names))
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			drop[name] = true
		}
	}
	if len(drop) == 0 {
		return nil
	}
	e.config.FullFingers = e.config.FullFingers.Filter(func(item *FullFinger) bool {
		return item == nil || item.Finger == nil || !drop[item.Finger.Name]
	})
	return nil
}
