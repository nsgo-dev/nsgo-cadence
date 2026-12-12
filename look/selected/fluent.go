//go:build windows

package selected

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/fluent"
)

// Look is the look this build links.
var Look look.Look = fluent.Look{}
