package spray

import (
	fingers "github.com/chainreactors/fingers"
	"github.com/chainreactors/spray/pkg"
)

// InstallFingerSource registers this engine's live finger container as the
// spray library's runtime finger source. The closure reads the current
// container on every call: Reload replaces it, so a snapshot would miss every
// change after the first one. A caller that never installs a source keeps the
// library's upstream rebuild path.
func (e *Engine) InstallFingerSource() {
	if e == nil {
		return
	}
	pkg.SetFingerSource(func() *fingers.Engine {
		if e.fingersEngine == nil {
			return nil
		}
		return e.fingersEngine.Get()
	})
}
