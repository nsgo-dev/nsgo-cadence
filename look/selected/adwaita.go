//go:build linux && !android

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/adwaita"
)

// Look is the look this build links.
var Look look.Look = adwaita.Look{}

// Options are the look's for nsgo.Run: the window without the system's
// title bar, as the shell draws GNOME's header bars.
var Options = adwaita.Window()
