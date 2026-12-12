//go:build nsgoharmony

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/harmony"
)

// Look is the look this build links.
var Look look.Look = harmony.Look{}
