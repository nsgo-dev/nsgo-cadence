//go:build android

package selected

import (
	"github.com/nsgo-dev/nsgo"

	"github.com/nsgo-dev/nsgo-cadence/look"
	"github.com/nsgo-dev/nsgo-cadence/look/material"
)

// Look is the look this build links.
var Look look.Look = material.Look{}

// Options are the look's for nsgo.Run: none, as it takes the window NSGo opens.
var Options []nsgo.Option
