package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/resources/locales"
)

// focus runs the focus timer.
func focus(cx *core.Scope) core.Node {
	return emptyPage(cx, func() string { return locales.Focus(cx) })
}
