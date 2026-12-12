// Package screens holds Cadence's screens, written once against the
// contract in look and never against a look package.
package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// Root returns the app's root drawn in l: the shell around its top-level
// sections, which read the model through store.Use.
func Root(l look.Look) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		look.Provide(cx, l)
		store.Provide(cx, store.New(cx))
		return look.Shell{
			Label: func() string { return locales.Sections(cx) },
			Destinations: []look.Destination{
				{ID: "today", Icon: look.IconToday, Title: func() string { return locales.Today(cx) }, Content: today},
				{ID: "focus", Icon: look.IconFocus, Title: func() string { return locales.Focus(cx) }, Content: focus},
				{ID: "statistics", Icon: look.IconStatistics, Title: func() string { return locales.Statistics(cx) }, Content: statistics},
				{ID: "settings", Icon: look.IconSettings, Title: func() string { return locales.Settings(cx) }, Content: settings},
			},
		}
	}
}

// emptyPage is a section's page before it has content.
func emptyPage(cx *core.Scope, title func() string) core.Node {
	return look.Page{Title: title, Children: []core.Node{
		look.Empty{Title: func() string { return locales.NothingYet(cx) }},
	}}
}
