package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// systemLanguage is the language choice of the system's language.
const systemLanguage = "system"

// settings holds the app's settings. The appearance follows the system's,
// so it has no setting.
func settings(cx *core.Scope) core.Node {
	s := store.Use(cx)
	return look.Page{
		Title: func() string { return locales.Settings(cx) },
		Children: []core.Node{
			look.Section{Children: []core.Node{
				look.Toggle{TestID: "reminders", Title: func() string { return locales.Reminders(cx) },
					On: func() bool { return !s.Settings().RemindersOff }, OnChange: func(on bool) { s.SetReminders(on) }},
			}},
			look.Section{Children: []core.Node{
				look.Choice{TestID: "language", Label: func() string { return locales.Language(cx) },
					Options: []look.Option{
						{ID: systemLanguage, Text: func() string { return locales.SystemLanguage(cx) }},
						{ID: "en", Text: func() string { return locales.English(cx) }},
						{ID: "zh-Hans", Text: func() string { return locales.SimplifiedChinese(cx) }},
					},
					Selected: func() string {
						if l := s.Settings().Language; l != "" {
							return l
						}
						return systemLanguage
					},
					OnSelect: func(id string) {
						if id == systemLanguage {
							id = ""
						}
						s.SetLanguage(id)
					}},
			}},
		},
	}
}
