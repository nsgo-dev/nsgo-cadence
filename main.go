// Command Cadence is a habit tracker and focus timer that looks native on
// each platform it runs on.
package main

import (
	"github.com/nsgo-dev/nsgo"

	"github.com/oneo-dev/test-project-07/look/selected"
	"github.com/oneo-dev/test-project-07/screens"
)

func main() { nsgo.Run(screens.Root(selected.Look), selected.Options...) }
