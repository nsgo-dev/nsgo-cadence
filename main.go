// Command Cadence is a habit tracker and focus timer that looks native on
// each platform it runs on.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-cadence/look/selected"
	"github.com/nsgo-dev/nsgo-cadence/screens"
)

func main() { nsgo.Run(app, selected.Options...) }

// app shows the screens as the main view. Run with the app's function
// rather than a root view, Windows and Linux give the app its tray icon
// and global shortcut too.
func app(cx *core.Scope) { nsgo.SetMainView(cx, screens.Root(selected.Look)) }
