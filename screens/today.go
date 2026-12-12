package screens

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// today lists the habits due today, to check them in.
func today(cx *core.Scope) core.Node {
	s := store.Use(cx)
	open := openEditor.Use(cx)
	return look.Page{
		Title: func() string { return locales.Today(cx) },
		Actions: []core.Node{look.Button{TestID: "new-habit", Icon: look.IconAdd, Kind: look.ButtonPrimary,
			Text: func() string { return locales.NewHabit(cx) }, OnPress: func() { open(newHabit) }}},
		Children: []core.Node{core.Show{
			When: func() bool { return len(s.Data().Habits) == 0 },
			Then: func(cx *core.Scope) core.Node {
				return look.Empty{TestID: "no-habits", Title: func() string { return locales.NoHabits(cx) }}
			},
			Else: func(cx *core.Scope) core.Node {
				return core.Show{
					When: func() bool { return len(s.Due()) == 0 },
					Then: func(cx *core.Scope) core.Node {
						return look.Empty{TestID: "nothing-due", Title: func() string { return locales.NothingDue(cx) }}
					},
					Else: func(cx *core.Scope) core.Node {
						return look.Section{Children: []core.Node{core.Each(s.Due, func(u model.Due) string { return u.Habit.ID }, dueRow)}}
					},
				}
			},
		}},
	}
}

// dueRow checks in the habit item is, or undoes today's check-in once it
// is complete.
func dueRow(cx *core.Scope, item func() model.Due, _ func() int) core.Node {
	s := store.Use(cx)
	open := openEditor.Use(cx)
	id := item().Habit.ID
	return look.CheckRow{
		TestID: "habit-" + id,
		Title:  func() string { return item().Habit.Name },
		Mark:   func() look.Mark { return markOf(item().Habit) },
		Detail: func() string {
			u := item()
			switch {
			case u.Habit.Period == model.Weekly:
				return locales.DoneThisWeek(cx, u.Done, u.Habit.Target)
			case u.Habit.Target > 1:
				return locales.DoneToday(cx, u.Done, u.Habit.Target)
			}
			return ""
		},
		Done:      func() bool { return item().Complete() },
		Progress:  func() float64 { u := item(); return min(float64(u.Done)/float64(u.Habit.Target), 1) },
		EditLabel: func() string { return locales.Edit(cx, item().Habit.Name) },
		OnEdit:    func() { open(id) },
		OnPress: func() {
			if u := item(); u.Complete() && u.Today > 0 {
				s.UndoCheckIn(id)
				return
			}
			s.CheckIn(id)
		},
	}
}
