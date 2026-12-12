package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/resources/locales"
)

// settings holds the app's settings.
func settings(cx *core.Scope) core.Node {
	return emptyPage(cx, func() string { return locales.Settings(cx) })
}
