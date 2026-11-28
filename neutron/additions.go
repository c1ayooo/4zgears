package neutron

import (
	"context"
	"fmt"
	"strings"

	"github.com/chainreactors/sdk/pkg/provider"
	"github.com/chainreactors/sdk/pkg/types"
)

// AddPocs adds templates to the current engine and compiles them.
func (e *Engine) AddPocs(pocs []*types.Template) error {
	if len(pocs) == 0 {
		return fmt.Errorf("pocs cannot be empty")
	}
	if e.config == nil {
		e.config = NewConfig()
	}

	if e.templates == nil && e.config.Templates.Len() > 0 {
		e.templates = e.compileTemplates(e.config.Templates.Templates())
	}

	compiled := e.compileTemplates(pocs)
	if len(compiled) == 0 {
		return fmt.Errorf("no templates compiled")
	}

	e.templates = append(e.templates, compiled...)
	e.config.Templates = e.config.Templates.Merge(pocs)
	return nil
}

// AddPocsFile loads templates from a yaml file or directory and adds them.
func (e *Engine) AddPocsFile(path string) error {
	p := provider.NewFileProvider("", path)
	pocs, err := p.POCs(context.Background())
	if err != nil {
		return err
	}
	return e.AddPocs(pocs)
}

// RemovePocs drops the templates with the given ids from the running set and
// from the configuration, compiling nothing: what stays keeps the transport it
// was compiled with. AddPocs appends, so a rewrite is RemovePocs followed by
// AddPocs, in that order — the other way round would take the new version out
// with the old one. The id is the key because selectors dedupe by it; an id
// the engine does not hold is not an error.
func (e *Engine) RemovePocs(ids ...string) error {
	if e == nil || e.config == nil {
		return fmt.Errorf("engine is not configured")
	}
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id = strings.ToLower(strings.TrimSpace(id)); id != "" {
			drop[id] = true
		}
	}
	if len(drop) == 0 {
		return nil
	}
	// A set that is empty but not nil: AddPocs reads nil as "never loaded"
	// and would compile the whole configuration again.
	kept := make([]*types.Template, 0, len(e.templates))
	for _, tpl := range e.templates {
		if tpl != nil && drop[strings.ToLower(strings.TrimSpace(tpl.Id))] {
			continue
		}
		kept = append(kept, tpl)
	}
	e.templates = kept
	e.config.Templates = e.config.Templates.Filter(func(tpl *types.Template) bool {
		return tpl == nil || !drop[strings.ToLower(strings.TrimSpace(tpl.Id))]
	})
	return nil
}
