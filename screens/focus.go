package screens

import (
	"fmt"
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// focusLengths are the lengths a focus session can be set to, in minutes.
var focusLengths = []int{15, 25, 50}

// noHabit is the habit picker's choice of no habit.
const noHabit = "none"

// focus runs the focus timer.
func focus(cx *core.Scope) core.Node {
	s := store.Use(cx)
	length := core.NewSignal(cx, int(model.FocusLength/time.Minute))
	chosen := core.NewSignal(cx, noHabit)
	// tick moves on each second of the time left while a session runs,
	// for what reads it.
	tick := core.NewSignal(cx, 0)
	active := func() (model.FocusSession, bool) { return s.Data().ActiveFocus() }
	cx.Effect(func() {
		tick.Get()
		if f, ok := active(); ok && f.Running() {
			// The next tick is when the time left reaches a whole second.
			next := f.Remaining(cx.WallTime()) % time.Second
			if next == 0 {
				next = time.Second
			}
			cx.AfterFunc(next, func() { tick.Update(func(n int) int { return n + 1 }) })
		}
	})
	idle := func() bool { _, ok := active(); return !ok }
	habit := func() (model.Habit, bool) {
		id := chosen.Get()
		if f, ok := active(); ok {
			id = f.HabitID
		}
		return s.Data().Habit(id)
	}

	lengths := make([]look.Option, len(focusLengths))
	for i, m := range focusLengths {
		lengths[i] = look.Option{ID: strconv.Itoa(m), Text: func() string { return locales.Minutes(cx, m) }}
	}
	return look.Page{
		Title: func() string { return locales.Focus(cx) },
		Children: []core.Node{
			look.Countdown{TestID: "countdown",
				Text: func() string {
					tick.Get()
					left := time.Duration(length.Get()) * time.Minute
					if f, ok := active(); ok {
						left = f.Remaining(cx.WallTime())
					}
					secs := int((left + time.Second - 1) / time.Second)
					return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
				},
				Progress: func() float64 {
					tick.Get()
					if f, ok := active(); ok {
						return float64(f.Focused(cx.WallTime())) / float64(f.Length)
					}
					return 0
				},
				Label: func() string {
					if f, ok := active(); ok && f.Paused() {
						return locales.Paused(cx)
					}
					if h, ok := habit(); ok {
						return h.Name
					}
					return ""
				},
			},
			core.Show{When: idle,
				Then: func(cx *core.Scope) core.Node {
					return look.Section{Children: []core.Node{
						look.Choice{TestID: "focus-length", Label: func() string { return locales.Length(cx) }, Options: lengths,
							Selected: func() string { return strconv.Itoa(length.Get()) },
							OnSelect: func(id string) { m, _ := strconv.Atoi(id); length.Set(m) }},
						look.Select{TestID: "focus-habit", Label: func() string { return locales.Habit(cx) },
							Options: func() []look.Option {
								options := []look.Option{{ID: noHabit, Text: func() string { return locales.NoHabit(cx) }}}
								for _, h := range s.Data().Habits {
									options = append(options, look.Option{ID: h.ID, Text: func() string { return h.Name }})
								}
								return options
							},
							Selected: func() string {
								if h, ok := habit(); ok {
									return h.ID
								}
								return noHabit
							},
							OnSelect: chosen.Set},
						look.Actions{Children: []core.Node{
							look.Button{TestID: "focus-start", Kind: look.ButtonPrimary, Text: func() string { return locales.Start(cx) },
								OnPress: func() {
									id := ""
									if h, ok := habit(); ok {
										id = h.ID
									}
									s.StartFocus(id, time.Duration(length.Get())*time.Minute)
								}},
						}},
					}}
				},
				Else: func(cx *core.Scope) core.Node {
					return look.Actions{Children: []core.Node{
						core.Show{When: func() bool { f, _ := active(); return f.Running() },
							Then: func(cx *core.Scope) core.Node {
								return look.Button{TestID: "focus-pause", Kind: look.ButtonPrimary, Text: func() string { return locales.Pause(cx) },
									OnPress: func() { s.PauseFocus() }}
							},
							Else: func(cx *core.Scope) core.Node {
								return look.Button{TestID: "focus-resume", Kind: look.ButtonPrimary, Text: func() string { return locales.Resume(cx) },
									OnPress: func() { s.ResumeFocus() }}
							}},
						look.Button{TestID: "focus-finish", Text: func() string { return locales.Finish(cx) }, OnPress: func() { s.FinishFocus() }},
					}}
				}},
		},
	}
}
