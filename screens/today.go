package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/resources/locales"
)

// today lists the habits due today, to check them in.
func today(cx *core.Scope) core.Node {
	return emptyPage(cx, func() string { return locales.Today(cx) })
}
