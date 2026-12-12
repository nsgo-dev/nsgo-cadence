//go:build darwin || ios

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/apple"
)

// Look is the look this build links.
var Look look.Look = apple.Look{}
