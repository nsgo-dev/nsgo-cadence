package screens

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/apple"
	"github.com/oneo-dev/test-project-07/look/web"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// t0 is 08:00 on a Tuesday.
var t0 = time.Date(2026, time.December, 8, 8, 0, 0, 0, time.UTC)

// looks are those the screens are tested in: the web look, the first
// whole one, and a look that still draws the placeholders.
var looks = []struct {
	name string
	look look.Look
}{{"web", web.Look{}}, {"placeholder", apple.Look{}}}

// eachLook runs test in each look, on a phone's window or, with wide, a
// desktop's.
func eachLook(t *testing.T, test func(t *testing.T, app *nsgotest.App), opts ...nsgotest.Option) {
	for _, l := range looks {
		t.Run(l.name, func(t *testing.T) {
			opts := append([]nsgotest.Option{nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.PendingAlerts()}, opts...)
			test(t, nsgotest.Start(t, Root(l.look), opts...))
		})
	}
}

// addHabit adds a habit named name with the editor, choosing its symbol
// and color and repeating every week when weekly is set.
func addHabit(app *nsgotest.App, name string, weekly bool, target int) {
	app.Press("id:tab-today")
	app.Press("id:new-habit")
	app.Type("id:habit-name", name)
	app.Press("id:habit-icon-book")
	app.Press("id:habit-color-teal")
	if weekly {
		app.Press("id:habit-period-week")
	}
	for range target - 1 {
		app.Press("id:habit-target-plus")
	}
	app.Press("id:habit-save")
	app.WaitForGone("id:habit-save", time.Second)
}

// checked reports whether the habit named name is checked off on Today.
func checked(app *nsgotest.App, name string) bool {
	return app.Find("role:checkbox " + name).Props.Checked
}

// confirm answers the question the delete button asks, as each look asks
// it.
func confirm(app *nsgotest.App, button string) {
	if app.Exists("id:" + button + "-confirmed") {
		app.Press("id:" + button + "-confirmed")
		return
	}
	app.Answer(1)
}

// choose picks the option id of the select with testID, opening it first
// where the look shows its options on demand.
func choose(app *nsgotest.App, testID, id string) {
	if !app.Exists("id:" + testID + "-" + id) {
		app.Press("id:" + testID)
	}
	app.Press("id:" + testID + "-" + id)
}

func TestTodayStartsEmpty(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		app.Find("id:no-habits")
		app.Press("id:tab-statistics")
		app.Find("id:no-statistics")
	})
}

func TestCheckInAndUndo(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		if checked(app, "Read") {
			t.Fatal("a new habit is checked off")
		}
		app.Press("role:checkbox Read")
		if !checked(app, "Read") {
			t.Fatal("pressing the habit did not check it in")
		}
		app.Press("role:checkbox Read")
		if checked(app, "Read") {
			t.Fatal("pressing a checked habit did not undo its check-in")
		}
	})
}

func TestTargetsCountCheckIns(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Water", false, 3)
		addHabit(app, "Run", true, 2)
		app.Find("text:0/3 today")
		app.Find("text:0/2 this week")
		app.Press("role:checkbox Water")
		app.Press("role:checkbox Water")
		app.Find("text:2/3 today")
		app.Press("role:checkbox Water")
		if !checked(app, "Water") {
			t.Fatal("three check-ins did not complete a target of three")
		}
		// A complete habit's press undoes today's latest check-in.
		app.Press("role:checkbox Water")
		app.Find("text:2/3 today")
	})
}

func TestEditAndDeleteHabit(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("label:Edit Read")
		if got := app.Find("id:habit-name").Text; got != "Read" {
			t.Fatalf("the editor opened on %q, want Read", got)
		}
		app.Clear("id:habit-name")
		if app.Enabled("id:habit-save") {
			t.Fatal("a habit without a name can be saved")
		}
		app.Type("id:habit-name", "Read a book")
		app.Press("id:habit-remind")
		app.Press("id:habit-save")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("role:checkbox Read a book")

		app.Press("label:Edit Read a book")
		app.Press("id:habit-delete")
		confirm(app, "habit-delete")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("id:no-habits")
	})
}

func TestCancelKeepsHabit(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("label:Edit Read")
		app.Clear("id:habit-name")
		app.Type("id:habit-name", "Write")
		app.Press("id:habit-cancel")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("role:checkbox Read")
	})
}

func TestFocusSession(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		id := firstHabitID(t, app)
		app.Press("id:tab-focus")
		app.Press("id:focus-length-15")
		app.Find("text:15:00")
		choose(app, "focus-habit", id)
		app.Press("id:focus-start")
		app.Advance(time.Minute)
		app.Find("text:14:00")
		app.Press("id:focus-pause")
		app.Advance(time.Minute)
		app.Find("text:14:00")
		app.Find("text:Paused")
		app.Press("id:focus-resume")
		app.Advance(5 * time.Second)
		app.Find("text:13:55")
		app.Press("id:focus-finish")
		app.Find("id:focus-start")
		app.Press("id:tab-today")
		if !checked(app, "Read") {
			t.Fatal("finishing a focus session tied to Read did not check it in")
		}
	})
}

func TestFocusRunsOut(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		app.Press("id:tab-focus")
		app.Press("id:focus-start")
		app.Find("text:25:00")
		app.Advance(25 * time.Minute)
		app.Find("id:focus-start")
		app.Press("id:tab-statistics")
		app.Find("id:focus-time >> text:25 min")
	})
}

// firstHabitID is the ID of the habit the Today list shows first.
func firstHabitID(t *testing.T, app *nsgotest.App) string {
	t.Helper()
	for _, v := range app.Query("role:checkbox") {
		return strings.TrimPrefix(v.Props.TestID, "habit-")
	}
	t.Fatal("no habit on Today")
	return ""
}

func TestStatistics(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("role:checkbox Read")
		app.Press("id:tab-statistics")
		app.Find("text:1 day · best 1 day")
		app.Find("id:heat-map")
		app.Find("id:completion >> text:100%")
		app.Find("id:focus-time")
		// A row of the streaks opens its habit in the editor.
		app.Press("text:Read")
		if got := app.Find("id:habit-name").Text; got != "Read" {
			t.Fatalf("the editor opened on %q, want Read", got)
		}
	})
}

func TestSettings(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		app.Press("id:tab-settings")
		if !app.Find("id:reminders").Props.Checked {
			t.Fatal("reminders start off")
		}
		app.Press("id:reminders")
		if app.Find("id:reminders").Props.Checked {
			t.Fatal("reminders did not turn off")
		}
		app.Press("id:language-zh-Hans")
		app.Find("id:tab-today >> text:今天")
		app.Press("id:language-system")
		app.Find("id:tab-today >> text:Today")
	})
}

// TestKeepsSettings starts the app again on what the first run stored.
func TestKeepsSettings(t *testing.T) {
	stored := map[string]string{}
	first := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"))
	first.Press("id:tab-settings")
	first.Press("id:language-zh-Hans")
	first.Press("id:reminders")
	first.Settle()
	for _, k := range first.Storage().Keys() {
		v, _ := first.Storage().GetItem(k)
		stored[k] = v
	}
	again := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Storage(stored))
	again.Find("id:tab-today >> text:今天")
	again.Press("id:tab-settings")
	if again.Find("id:reminders").Props.Checked {
		t.Fatal("reminders turned back on")
	}
}

// TestWebShell shows the sidebar on a wide window and the bottom bar on a
// narrow one.
func TestWebShell(t *testing.T) {
	app := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Size(1280, 800))
	app.Find("text:Cadence")
	for _, id := range []string{"today", "focus", "statistics", "settings"} {
		app.Press("id:tab-" + id)
		app.Find("id:" + id)
	}
	app.Resize(390, 844)
	if app.Exists("text:Cadence") {
		t.Error("a phone's window shows the sidebar")
	}
	app.Press("id:tab-focus")
	app.Find("id:focus")
}

func TestWebFollowsAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Environment(core.Environment{Dark: dark}))
		if got := app.Find("id:today").Parent.Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the background is dark %v", dark, got)
		}
	}
}
