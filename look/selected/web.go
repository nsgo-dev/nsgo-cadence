//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package selected

import (
	"github.com/nsgo-dev/nsgo"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/web"
)

// Look is the look this build links.
var Look look.Look = web.Look{}

// Options are the look's for nsgo.Run: none, as it takes the window NSGo opens.
var Options []nsgo.Option
