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
	desktop.RegisterHotKey(cx, focusKey, func() { toggleFocus(s) })
	now := focusClock(cx, s)
	tray := desktop.NewTray(cx, desktop.TrayOptions{
		View: func(icx *core.Scope) core.Node {
			return trayIcon(icx, func() glyph { return glyphOf(s.Data(), now()) })
		},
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

// glyph is what the tray icon shows of focus.
type glyph struct {
	active, paused bool
	// steps are the iconSteps of a running session's time left, rounded up
	// so its last moments still show one.
	steps int
}

func glyphOf(d model.Data, now time.Time) glyph {
	f, ok := d.ActiveFocus()
	if !ok {
		return glyph{}
	}
	if f.Paused() {
		return glyph{active: true, paused: true}
	}
	return glyph{active: true, steps: int(math.Ceil(float64(f.Remaining(now)) / float64(f.Length) * iconSteps))}
}

// svg draws the glyph in an 18-point square: a ring around a timer's
// hands at rest, a pause sign, or a wedge of the time left clockwise from
// the top.
func (g glyph) svg() string {
	inside := `<path d="M9 4.75V9l2.75 1.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`
	switch {
	case g.paused:
		inside = `<rect x="5.75" y="5.25" width="2" height="7.5" rx="0.5" fill="currentColor"/>` +
			`<rect x="10.25" y="5.25" width="2" height="7.5" rx="0.5" fill="currentColor"/>`
	case g.active && g.steps >= iconSteps:
		inside = `<circle cx="9" cy="9" r="5" fill="currentColor"/>`
	case g.active && g.steps > 0:
		a := 2 * math.Pi * float64(g.steps) / iconSteps
		large := 0
		if g.steps*2 > iconSteps {
			large = 1
		}
		inside = fmt.Sprintf(`<path d="M9 9V4A5 5 0 %d 1 %.3f %.3fZ" fill="currentColor"/>`, large, 9+5*math.Sin(a), 9-5*math.Cos(a))
	case g.active:
		inside = ""
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18">` +
		`<circle cx="9" cy="9" r="7.25" fill="none" stroke="currentColor" stroke-width="1.5"/>` + inside + `</svg>`
}

// trayIcon draws the glyph of focus in the color of the text of the bar
// the icon sits in: the menu bar, the taskbar or the top bar, whose
// appearance a tray view's scope reports.
func trayIcon(cx *core.Scope, glyphNow func() glyph) core.Node {
	var (
		shown glyph
		svg   *core.SVG
	)
	return core.View{Class: "items-center justify-center h-full", Children: []core.Node{
		core.Icon{
			SVGFunc: func() *core.SVG {
				if g := glyphNow(); svg == nil || g != shown {
					parsed, err := core.ParseSVG([]byte(g.svg()))
					if err != nil {
						panic(err)
					}
					shown, svg = g, parsed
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
