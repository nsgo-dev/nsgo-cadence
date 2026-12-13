package services

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// focusKey starts a focus session from whichever app has the focus, or
// finishes the one under way. It takes three modifiers, as a global
// shortcut takes its keys from every other app.
const focusKey = "mod+alt+shift+f"

// iconSteps are how many steps the tray icon's wedge of the time left
// shrinks in, so the icon redraws a few times a minute, not each second.
const iconSteps = 48

// startTray shows the focus session under way in a tray icon on macOS,
// Windows and Linux: a wedge of the time left, which the tooltip and, on
// macOS, the text beside the icon count down. Its menu starts, pauses,
// resumes and finishes focus and checks today's habits in, and focusKey
// starts or finishes focus from any app. Elsewhere NewTray and
// RegisterHotKey do nothing.
func startTray(cx *core.Scope, s *store.Store) {
	now := focusClock(cx, s)
	tray := desktop.NewTray(cx, desktop.TrayOptions{
		View: func(icx *core.Scope) core.Node { return trayIcon(icx, s, now) },
		Menu: func() []desktop.MenuItem { return trayMenu(cx, s) },
	})
	if tray == nil {
		return
	}
	var title, tooltip string
	cx.Effect(func() {
		t, tip := trayText(locales.For(cx), s.Data(), now())
		if t != title {
			title = t
			tray.SetTitle(t)
		}
		if tip != tooltip {
			tooltip = tip
			tray.SetTooltip(tip)
		}
	})
	desktop.RegisterHotKey(cx, focusKey, func() { toggleFocus(s) })
}

// focusClock returns the wall time, which moves on for what reads it as
// each second of the running session's time left passes.
func focusClock(cx *core.Scope, s *store.Store) func() time.Time {
	tick := core.NewSignal(cx, 0)
	cx.Effect(func() {
		tick.Get()
		if f, ok := s.Data().ActiveFocus(); ok && f.Running() {
			next := f.Remaining(cx.WallTime()) % time.Second
			if next == 0 {
				next = time.Second
			}
			cx.AfterFunc(next, func() { tick.Update(func(n int) int { return n + 1 }) })
		}
	})
	return func() time.Time {
		tick.Get()
		return cx.WallTime()
	}
}

// toggleFocus starts a session of the usual length, tied to no habit, or
// finishes the one under way.
func toggleFocus(s *store.Store) {
	if _, ok := s.Data().ActiveFocus(); ok {
		s.FinishFocus()
		return
	}
	s.StartFocus("", model.FocusLength)
}

// trayText is the text beside the tray icon on macOS and its tooltip at
// now: the time left of the session under way, and none beside the icon
// without one.
func trayText(msgs locales.Messages, d model.Data, now time.Time) (title, tooltip string) {
	f, ok := d.ActiveFocus()
	if !ok {
		return "", msgs.AppName()
	}
	name := msgs.Focus()
	if h, ok := d.Habit(f.HabitID); ok {
		name = h.Name
	}
	left := clockText(f.Remaining(now))
	if f.Paused() {
		return left, name + " · " + msgs.Paused()
	}
	return left, name + " · " + msgs.TimeLeft(left)
}

// clockText is d as minutes and seconds, rounded up to a whole second.
func clockText(d time.Duration) string {
	secs := int((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

// trayMenu is the tray icon's menu: what can be done with focus, today's
// habits to check in, or undo once complete, as the Today list does, and
// the app's window.
func trayMenu(cx *core.Scope, s *store.Store) []desktop.MenuItem {
	msgs := locales.For(cx)
	var items []desktop.MenuItem
	f, ok := s.Data().ActiveFocus()
	switch {
	case !ok:
		items = append(items, desktop.MenuItem{Label: msgs.StartFocus(), Shortcut: focusKey, OnSelect: func() { toggleFocus(s) }})
	case f.Running():
		items = append(items, desktop.MenuItem{Label: msgs.Pause(), OnSelect: func() { s.PauseFocus() }})
	default:
		items = append(items, desktop.MenuItem{Label: msgs.Resume(), OnSelect: func() { s.ResumeFocus() }})
	}
	if ok {
		items = append(items, desktop.MenuItem{Label: msgs.FinishFocus(), Shortcut: focusKey, OnSelect: func() { toggleFocus(s) }})
	}
	items = append(items, desktop.MenuItem{Separator: true})
	due := s.Due()
	if len(due) == 0 {
		items = append(items, desktop.MenuItem{Label: msgs.NothingDue(), Disabled: true})
	}
	for _, u := range due {
		label := u.Habit.Name
		if detail := reminderBody(msgs, u); detail != "" {
			label += " · " + detail
		}
		id := u.Habit.ID
		items = append(items, desktop.MenuItem{Label: label, Checkable: true, Checked: u.Complete(), OnSelect: func() {
			if u.Complete() && u.Today > 0 {
				s.UndoCheckIn(id)
				return
			}
			s.CheckIn(id)
		}})
	}
	return append(items,
		desktop.MenuItem{Separator: true},
		desktop.MenuItem{Label: msgs.OpenApp(), OnSelect: func() { desktop.MainWindow(cx).Focus() }},
		desktop.MenuItem{Label: msgs.QuitApp(), Role: desktop.MenuQuit})
}

// trayIcon draws the tray icon in the menu bar's or the taskbar's color:
// a timer at rest, the wedge of the time left while a session runs, and
// a pause sign while it waits.
func trayIcon(cx *core.Scope, s *store.Store, now func() time.Time) core.Node {
	var (
		shown string
		svg   *core.SVG
	)
	return core.View{Class: "items-center justify-center h-full", Children: []core.Node{
		core.Icon{
			SVGFunc: func() *core.SVG {
				src := iconSVG(s.Data(), now())
				if src != shown {
					parsed, err := core.ParseSVG([]byte(src))
					if err != nil {
						panic(err)
					}
					shown, svg = src, parsed
				}
				return svg
			},
			StyleFunc: func() core.Style {
				c := core.RGB(0x000000)
				if cx.Dark() {
					c = core.RGB(0xffffff)
				}
				return core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: c}
			},
		},
	}}
}

// iconSVG is the tray icon of d's focus at now, 16 points square: a ring
// around a hand at rest, a pause sign while a session is paused, and a
// wedge of the time left, in iconSteps steps, while it runs.
func iconSVG(d model.Data, now time.Time) string {
	const ring = `<circle cx="8" cy="8" r="7" fill="none" stroke="currentColor" stroke-width="1.5"/>`
	inside := `<path d="M8 4.5V8l2.5 1.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`
	if f, ok := d.ActiveFocus(); ok {
		if f.Paused() {
			inside = `<rect x="5.25" y="4.75" width="2" height="6.5" rx="0.5" fill="currentColor"/>` +
				`<rect x="8.75" y="4.75" width="2" height="6.5" rx="0.5" fill="currentColor"/>`
		} else {
			inside = wedge(f.Remaining(now), f.Length)
		}
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">` + ring + inside + `</svg>`
}

// wedge is the part of a disc of left in length, clockwise from the top,
// rounded up to a step of iconSteps so the last moments still show one.
func wedge(left, length time.Duration) string {
	const r = 4.5
	steps := int(math.Ceil(float64(left) / float64(length) * iconSteps))
	switch {
	case steps <= 0:
		return ""
	case steps >= iconSteps:
		return fmt.Sprintf(`<circle cx="8" cy="8" r="%g" fill="currentColor"/>`, r)
	}
	a := 2 * math.Pi * float64(steps) / iconSteps
	x, y := 8+r*math.Sin(a), 8-r*math.Cos(a)
	large := 0
	if steps*2 > iconSteps {
		large = 1
	}
	return fmt.Sprintf(`<path d="M8 8V%g A%g %g 0 %d 1 %.3f %.3fZ" fill="currentColor"/>`, 8-r, r, r, large, x, y)
}
