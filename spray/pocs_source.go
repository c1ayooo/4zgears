package spray

import (
	"github.com/chainreactors/neutron/templates"
	"github.com/chainreactors/spray/pkg"
)

// InstallPocSource registers a live POC template source for the spray
// library's neutron check. The source is read on every per-call load; the
// library copies its slice (and never writes it), so the sdk neutron engine
// stays the single owner of the instance POCs.
func (e *Engine) InstallPocSource(source func() []*templates.Template) {
	if e == nil {
		return
	}
	pkg.SetPocSource(source)
}
