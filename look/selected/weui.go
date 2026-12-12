//go:build nsgominiprogram

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/weui"
)

// Look is the look this build links.
var Look look.Look = weui.Look{}
