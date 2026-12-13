package services

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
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
//
// The icon is a PNG rather than a drawn view: macOS tints a template
// image for whatever is behind the menu bar, and NSGo's Linux tray view
// leaves icons undrawn. Elsewhere it takes the color of the taskbar's or top bar's
// text: GNOME's top bar is dark in its light style too, and its hosts
// show a tray icon's pixels as they are.
func startTray(cx *core.Scope, s *store.Store) {
	desktop.RegisterHotKey(cx, focusKey, func() { toggleFocus(s) })
	now := focusClock(cx, s)
	tray := desktop.NewTray(cx, desktop.TrayOptions{
		Menu: func() []desktop.MenuItem { return trayMenu(cx, s) },
	})
	if tray == nil {
		return
	}
	var (
		// shown is the icon set last, nil before the first.
		shown          *trayIcon
		title, tooltip string
	)
	cx.Effect(func() {
		platform := cx.Env().OS()
		icon := trayIcon{glyph: glyphOf(s.Data(), now()), template: platform == core.OSMacOS}
		icon.light = !icon.template && (cx.Dark() || platform == core.OSLinux)
		if shown == nil || icon != *shown {
			shown = &icon
			tray.SetIcon(icon.png(), icon.template)
		}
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

// iconPixels is how many pixels square the tray icon is: twice the 18
// points macOS shows it at, which Windows and Linux scale down.
const iconPixels = 36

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

// covers reports whether the glyph covers the point x, y of its 18-point
// square: a ring around a timer's hands at rest, a pause sign, or a wedge
// of the time left clockwise from the top.
func (g glyph) covers(x, y float64) bool {
	dx, dy := x-9, y-9
	r := math.Hypot(dx, dy)
	if r >= 6.5 && r <= 8 {
		return true
	}
	switch {
	case !g.active:
		return nearSegment(x, y, 9, 9, 9, 4.75) || nearSegment(x, y, 9, 9, 11.75, 10.5)
	case g.paused:
		return y >= 5.25 && y <= 12.75 && (x >= 5.75 && x <= 7.75 || x >= 10.25 && x <= 12.25)
	}
	if r > 5 || g.steps <= 0 {
		return false
	}
	// The angle clockwise from the top, from 0 to 1 of a turn.
	turn := math.Atan2(dx, -dy) / (2 * math.Pi)
	if turn < 0 {
		turn++
	}
	return turn*iconSteps <= float64(g.steps)
}

// nearSegment reports whether x, y is within a hand's half width of the
// segment from x0, y0 to x1, y1, so the hand has round ends.
func nearSegment(x, y, x0, y0, x1, y1 float64) bool {
	vx, vy := x1-x0, y1-y0
	t := max(0, min(1, ((x-x0)*vx+(y-y0)*vy)/(vx*vx+vy*vy)))
	return math.Hypot(x-x0-t*vx, y-y0-t*vy) <= 0.75
}

// trayIcon is the tray icon: a glyph, black for macOS to tint as a
// template, or black or white for the bar behind it.
type trayIcon struct {
	glyph
	template, light bool
}

// png draws the icon as a PNG, smoothing its edges by sampling each pixel
// four by four.
func (ic trayIcon) png() []byte {
	const samples = 4
	var c uint8
	if ic.light {
		c = 0xff
	}
	img := image.NewNRGBA(image.Rect(0, 0, iconPixels, iconPixels))
	scale := 18.0 / iconPixels
	for py := range iconPixels {
		for px := range iconPixels {
			hits := 0
			for sy := range samples {
				for sx := range samples {
					x := (float64(px) + (float64(sx)+0.5)/samples) * scale
					y := (float64(py) + (float64(sy)+0.5)/samples) * scale
					if ic.covers(x, y) {
						hits++
					}
				}
			}
			img.SetNRGBA(px, py, color.NRGBA{c, c, c, uint8(hits * 255 / (samples * samples))})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}
