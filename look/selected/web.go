//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/web"
)

// Look is the look this build links.
var Look look.Look = web.Look{}
