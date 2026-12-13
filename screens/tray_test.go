package screens

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// focusKey is the global shortcut that starts or finishes focus.
const focusKey = "mod+alt+shift+f"

// onDesktops runs test on macOS, Windows and Linux, where the app has
// its tray icon and global shortcut, started as main starts it: with the
// app's function, without which Windows and Linux give it neither.
func onDesktops(t *testing.T, test func(t *testing.T, app *nsgotest.App), opts ...nsgotest.Option) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	for i, l := range looks {
		if l.name != "mac" && l.name != "windows" && l.name != "linux" {
			continue
		}
		t.Run(l.name, func(t *testing.T) {
			opts := append([]nsgotest.Option{nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.PendingAlerts()},
				append(deviceOpts(i, nil), opts...)...)
			test(t, nsgotest.StartApp(t, func(cx *core.Scope) { nsgo.SetMainView(cx, Root(l.look)) }, opts...))
		})
	}
}

// trayMenu opens the tray icon's menu and returns its items.
func trayMenu(app *nsgotest.App) []nsgotest.MenuItem {
	app.ClickTray("index:0", core.MouseButtonRight)
	return app.PopupMenu
}

func labels(items []nsgotest.MenuItem) []string {
	var out []string
	for _, it := range items {
		if !it.Separator {
			out = append(out, it.Label)
		}
	}
	return out
}

func TestTrayControlsFocus(t *testing.T) {
	onDesktops(t, func(t *testing.T, app *nsgotest.App) {
		tr := app.Tray("index:0")
		if tr.Title != "" || tr.Tooltip != "Cadence" || len(tr.Icon) == 0 {
			t.Errorf("the tray at rest shows %q beside a tooltip of %q, want an icon with nothing beside it and Cadence", tr.Title, tr.Tooltip)
		}
		// macOS tints a template icon for the menu bar.
		if mac := strings.HasSuffix(t.Name(), "/mac"); tr.Template != mac {
			t.Errorf("the icon is a template: %v, want %v", tr.Template, mac)
		}
		if got, want := labels(trayMenu(app)), []string{"Start focus", "Nothing due today", "Open Cadence", "Quit Cadence"}; !slices.Equal(got, want) {
			t.Errorf("the menu at rest lists %q, want %q", got, want)
		}
		app.ChoosePopup("Start focus")
		show(app, "focus")
		app.Find("id:focus-pause")
		if tr := app.Tray("index:0"); tr.Title != "25:00" || tr.Tooltip != "Focus · 25:00 left" {
			t.Errorf("a session just started shows %q and %q, want 25:00 and Focus · 25:00 left", tr.Title, tr.Tooltip)
		}

		app.Advance(time.Minute + time.Second)
		if tr := app.Tray("index:0"); tr.Title != "23:59" {
			t.Errorf("a minute and a second in, the tray shows %q, want 23:59", tr.Title)
		}
		if got, want := labels(trayMenu(app)), []string{"Pause", "Finish focus", "Nothing due today", "Open Cadence", "Quit Cadence"}; !slices.Equal(got, want) {
			t.Errorf("the menu of a running session lists %q, want %q", got, want)
		}
		app.ChoosePopup("Pause")
		app.Find("id:focus-resume")
		if tr := app.Tray("index:0"); tr.Title != "23:59" || tr.Tooltip != "Focus · Paused" {
			t.Errorf("a paused session shows %q and %q, want 23:59 and Focus · Paused", tr.Title, tr.Tooltip)
		}
		app.Advance(time.Minute)
		if tr := app.Tray("index:0"); tr.Title != "23:59" {
			t.Errorf("a paused session moved on to %q", tr.Title)
		}
		trayMenu(app)
		app.ChoosePopup("Resume")
		app.Find("id:focus-pause")
		trayMenu(app)
		app.ChoosePopup("Finish focus")
		app.Find("id:focus-start")
		if tr := app.Tray("index:0"); tr.Title != "" || tr.Tooltip != "Cadence" {
			t.Errorf("the tray after the session shows %q and %q, want nothing and Cadence", tr.Title, tr.Tooltip)
		}
	})
}

func TestTrayChecksHabitsIn(t *testing.T) {
	onDesktops(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		addHabit(app, "Water", false, 3)
		menu := trayMenu(app)
		if got, want := labels(menu), []string{"Start focus", "Read", "Water · 0/3 today", "Open Cadence", "Quit Cadence"}; !slices.Equal(got, want) {
			t.Fatalf("the menu lists %q, want %q", got, want)
		}
		app.ChoosePopup("Read")
		if !checked(app, "Read") {
			t.Error("choosing Read in the tray did not check it in")
		}
		menu = trayMenu(app)
		if i := slices.IndexFunc(menu, func(it nsgotest.MenuItem) bool { return it.Label == "Read" }); i < 0 || !menu[i].Checked {
			t.Error("the menu does not check Read off once it is checked in")
		}
		app.ChoosePopup("Water · 0/3 today")
		trayMenu(app)
		app.ChoosePopup("Water · 1/3 today")
		if got := labels(trayMenu(app)); !slices.Contains(got, "Water · 2/3 today") {
			t.Errorf("after two check-ins the menu lists %q, want Water · 2/3 today", got)
		}
		app.ChoosePopup("Read")
		if checked(app, "Read") {
			t.Error("choosing Read again in the tray did not undo its check-in")
		}
	})
}

func TestShortcutStartsAndFinishesFocus(t *testing.T) {
	onDesktops(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		show(app, "focus")
		app.HotKey(focusKey)
		app.Find("id:focus-pause")
		if tr := app.Tray("index:0"); tr.Title != "25:00" {
			t.Errorf("the shortcut started a session the tray shows as %q, want 25:00", tr.Title)
		}
		app.HotKey(focusKey)
		app.Find("id:focus-start")
		// The session was tied to no habit, so finishing it checks none in.
		show(app, "today")
		if checked(app, "Read") {
			t.Error("the shortcut's session checked Read in")
		}
	})
}

func TestNoTrayOnPhones(t *testing.T) {
	onPhones(t, func(t *testing.T, app *nsgotest.App) {
		if trays := app.Trays(); len(trays) != 0 {
			t.Errorf("a phone shows tray icons %+v", trays)
		}
	})
}
