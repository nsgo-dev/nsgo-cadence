//go:build windows

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/fluent"
)

// Look is the look this build links.
var Look look.Look = fluent.Look{}

// Options are the look's for nsgo.Run: the window on Mica, under the
// shell's own title bar.
var Options = fluent.Window()
