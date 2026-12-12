package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/resources/locales"
)

// statistics shows streaks, check-ins and focus time.
func statistics(cx *core.Scope) core.Node {
	return emptyPage(cx, func() string { return locales.Statistics(cx) })
}
