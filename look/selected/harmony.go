//go:build nsgoharmony

package selected

import (
	"github.com/nsgo-dev/nsgo"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/harmony"
)

// Look is the look this build links.
var Look look.Look = harmony.Look{}

// Options are the look's for nsgo.Run: none, as it takes the window NSGo opens.
var Options []nsgo.Option
