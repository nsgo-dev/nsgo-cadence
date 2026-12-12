// Package screens holds Cadence's screens, written once against the
// contract in look and never against a look package.
package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/services"
	"github.com/oneo-dev/test-project-07/store"
)

// Root returns the app's root drawn in l: the shell around its top-level
// sections, which read the model through store.Use, and the habit editor
// above them. The platform's services follow the same store.
func Root(l look.Look) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		look.Provide(cx, l)
		s := store.New(cx)
		store.Provide(cx, s)
		services.Start(cx, s)
		return look.Shell{
			Title: func() string { return locales.AppName(cx) },
			Label: func() string { return locales.Sections(cx) },
			Destinations: []look.Destination{
				{ID: "today", Icon: look.IconToday, Title: func() string { return locales.Today(cx) }, Content: today},
				{ID: "focus", Icon: look.IconFocus, Title: func() string { return locales.Focus(cx) }, Content: focus},
				{ID: "statistics", Icon: look.IconStatistics, Title: func() string { return locales.Statistics(cx) }, Content: statistics},
				{ID: "settings", Icon: look.IconSettings, Title: func() string { return locales.Settings(cx) }, Content: settings},
			},
			Above: []core.Node{editor(cx)},
		}
	}
}

// markOf is how the look draws h.
func markOf(h model.Habit) look.Mark { return look.Mark{Icon: h.Icon, Color: h.Color} }
