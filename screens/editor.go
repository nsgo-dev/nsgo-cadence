package screens

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/services"
	"github.com/oneo-dev/test-project-07/store"
)

// newHabit is what the editor edits while it adds a habit.
const newHabit = "new"

// openEditor opens the habit editor on the habit with an ID, or on a new
// one for newHabit.
var openEditor = core.NewKey[func(id string)]("cadence/editor", nil)

// editor is the habit editor, which adds, changes and deletes habits. It
// provides openEditor under cx.
func editor(cx *core.Scope) core.Node {
	s := store.Use(cx)
	editing := core.NewSignal(cx, "")
	name := core.NewSignal(cx, "")
	mark := core.NewSignal(cx, look.Mark{})
	period := core.NewSignal(cx, model.Daily)
	target := core.NewSignal(cx, 1)
	remind := core.NewSignal(cx, false)
	at := core.NewSignal(cx, model.TimeOfDay{Hour: 9})

	openEditor.Provide(cx, func(id string) {
		h, ok := s.Data().Habit(id)
		if !ok {
			id = newHabit
			h = model.Habit{Icon: look.HabitIcons[0], Color: look.HabitColors[len(s.Data().Habits)%len(look.HabitColors)], Period: model.Daily, Target: 1}
		}
		cx.Batch(func() {
			name.Set(h.Name)
			mark.Set(markOf(h))
			period.Set(h.Period)
			target.Set(h.Target)
			remind.Set(h.Reminder != nil)
			if h.Reminder != nil {
				at.Set(*h.Reminder)
			} else {
				at.Set(model.TimeOfDay{Hour: 9})
			}
			editing.Set(id)
		})
	})
	adding := func() bool { return editing.Get() == newHabit }
	closeIt := func() { editing.Set("") }
	save := func() {
		h := model.Habit{ID: editing.Get(), Name: name.Get(), Icon: mark.Get().Icon, Color: mark.Get().Color, Period: period.Get(), Target: target.Get()}
		if remind.Get() {
			r := at.Get()
			h.Reminder = &r
		}
		var err error
		if adding() {
			_, err = s.AddHabit(h)
		} else {
			err = s.UpdateHabit(h)
		}
		if err == nil {
			closeIt()
		}
	}

	fields := []core.Node{
		look.Field{TestID: "habit-name", Label: func() string { return locales.Name(cx) }, Value: name.Get, OnChange: name.Set},
		look.MarkChoice{TestID: "habit-icon", Kind: look.MarkIcons, Label: func() string { return locales.Icon(cx) }, Value: mark.Get,
			OnSelect: func(n string) { mark.Update(func(m look.Mark) look.Mark { m.Icon = n; return m }) }},
		look.MarkChoice{TestID: "habit-color", Kind: look.MarkColors, Label: func() string { return locales.Color(cx) }, Value: mark.Get,
			OnSelect: func(n string) { mark.Update(func(m look.Mark) look.Mark { m.Color = n; return m }) }},
		look.Choice{TestID: "habit-period", Label: func() string { return locales.Repeat(cx) },
			Options: []look.Option{
				{ID: string(model.Daily), Text: func() string { return locales.EveryDay(cx) }},
				{ID: string(model.Weekly), Text: func() string { return locales.EveryWeek(cx) }},
			},
			Selected: func() string { return string(period.Get()) }, OnSelect: func(id string) { period.Set(model.Period(id)) }},
		look.Stepper{TestID: "habit-target", Label: func() string { return locales.Target(cx) }, Min: 1, Max: 99,
			Value: target.Get, OnChange: target.Set,
			Text: func() string {
				if period.Get() == model.Weekly {
					return locales.TimesAWeek(cx, target.Get())
				}
				return locales.TimesADay(cx, target.Get())
			}},
		look.Toggle{TestID: "habit-remind", Title: func() string { return locales.Reminder(cx) }, On: remind.Get,
			OnChange: func(on bool) {
				remind.Set(on)
				if on {
					services.AskForReminders(cx)
				}
			}},
		core.Show{When: remind.Get, Then: func(cx *core.Scope) core.Node {
			return look.TimeField{TestID: "habit-time", Label: func() string { return locales.ReminderTime(cx) },
				Value:    func() (int, int) { t := at.Get(); return t.Hour, t.Minute },
				OnChange: func(h, m int) { at.Set(model.TimeOfDay{Hour: h, Minute: m}) }}
		}},
		core.Show{When: func() bool { return !adding() }, Then: func(cx *core.Scope) core.Node {
			return look.Button{TestID: "habit-delete", Kind: look.ButtonDestructive, Text: func() string { return locales.DeleteHabit(cx) },
				Confirm: &look.Confirm{
					Title:   func() string { return locales.DeleteHabitTitle(cx, name.Get()) },
					Detail:  func() string { return locales.DeleteHabitDetail(cx) },
					Confirm: func() string { return locales.Delete(cx) },
					Cancel:  func() string { return locales.Cancel(cx) },
				},
				OnPress: func() {
					if s.DeleteHabit(editing.Get()) == nil {
						closeIt()
					}
				}}
		}},
	}
	return look.Sheet{TestID: "editor", Open: func() bool { return editing.Get() != "" }, OnClose: closeIt,
		Title: func() string {
			if adding() {
				return locales.NewHabit(cx)
			}
			return locales.EditHabit(cx)
		},
		Children: fields,
		Actions: []core.Node{
			look.Button{TestID: "habit-cancel", Text: func() string { return locales.Cancel(cx) }, OnPress: closeIt},
			look.Button{TestID: "habit-save", Kind: look.ButtonPrimary, Text: func() string { return locales.Save(cx) }, OnPress: save,
				Disabled: func() bool { return strings.TrimSpace(name.Get()) == "" }},
		},
	}
}
