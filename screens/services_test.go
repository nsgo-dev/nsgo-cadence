package screens

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/widget"
)

// onPhones runs test on an iPhone and an Android phone, where the app
// has its widget and Live Activity.
func onPhones(t *testing.T, test func(t *testing.T, app *nsgotest.App), opts ...nsgotest.Option) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	for i, l := range looks {
		if l.name != "iphone" && l.name != "android" {
			continue
		}
		t.Run(l.name, func(t *testing.T) {
			opts := append([]nsgotest.Option{nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.PendingAlerts(),
				nsgotest.Widgets(true), nsgotest.LiveActivities(true)}, append(deviceOpts(i, nil), opts...)...)
			test(t, nsgotest.Start(t, Root(l.look), opts...))
		})
	}
}

// widgetTexts are the texts the progress widget shows now in family, as
// the system picks them.
func widgetTexts(t *testing.T, app *nsgotest.App, family widget.Family) []string {
	t.Helper()
	entries := app.Widgets()["progress"]
	if len(entries) == 0 {
		t.Fatal("the app published no timeline for the progress widget")
	}
	e := entries[0]
	v := e.View
	if f, ok := e.Families[family]; ok {
		v = f
	}
	return texts(v)
}

func texts(v widget.View) []string {
	switch v := v.(type) {
	case widget.Text:
		return []string{v.Content}
	case widget.Column:
		return childTexts(v.Children)
	case widget.Row:
		return childTexts(v.Children)
	case widget.Stack:
		return childTexts(v.Children)
	}
	return nil
}

func childTexts(children []widget.View) []string {
	var out []string
	for _, c := range children {
		out = append(out, texts(c)...)
	}
	return out
}

func TestWidgetFollowsCheckIns(t *testing.T) {
	onPhones(t, func(t *testing.T, app *nsgotest.App) {
		if got := widgetTexts(t, app, widget.Small); !slices.Contains(got, "Nothing due today") {
			t.Errorf("the widget shows %q without habits, want Nothing due today", got)
		}
		addHabit(app, "Read", false, 1)
		addHabit(app, "Water", false, 3)
		app.Press("role:checkbox Read")
		if got := widgetTexts(t, app, widget.Small); !slices.Contains(got, "1/2") {
			t.Errorf("the small widget shows %q after one of two habits, want 1/2", got)
		}
		app.Press("role:checkbox Water")
		medium := widgetTexts(t, app, widget.Medium)
		// The habits still to do come first.
		if i, j := slices.Index(medium, "Water"), slices.Index(medium, "Read"); i < 0 || j < 0 || i > j {
			t.Errorf("the medium widget lists %q, want Water before Read", medium)
		}
		if !slices.Contains(medium, "1/3") {
			t.Errorf("the medium widget lists %q, want Water's 1/3", medium)
		}
		app.Press("role:checkbox Read")
		if got := widgetTexts(t, app, widget.Small); !slices.Contains(got, "0/2") {
			t.Errorf("the small widget shows %q after undoing Read, want 0/2", got)
		}
		// From midnight on, the widget shows the next day, whose habits
		// are still to do.
		entries := app.Widgets()["progress"]
		if len(entries) != 2 || !entries[1].Date.Equal(t0.Truncate(24*time.Hour).Add(24*time.Hour)) {
			t.Fatalf("the widget's timeline is %v, want today's entry and one at midnight", entries)
		}
		if got := texts(entries[1].View); !slices.Contains(got, "0/2") {
			t.Errorf("the widget shows %q from midnight, want 0/2", got)
		}
	})
}

func TestFocusLiveActivity(t *testing.T) {
	onPhones(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		id := firstHabitID(t, app)
		show(app, "focus")
		choose(app, "focus-habit", id)
		app.Press("id:focus-start")
		activities := app.LiveActivities()
		if len(activities) != 1 {
			t.Fatalf("starting a session started %d activities, want 1", len(activities))
		}
		c := activities[0].Changes[0].Content
		due := c.Timer
		if c.Title != "Read" || !near(due, t0.Add(25*time.Minute)) {
			t.Errorf("the activity shows %q counting to %v, want Read counting to %v", c.Title, due, t0.Add(25*time.Minute))
		}

		app.Advance(time.Minute)
		app.Press("id:focus-pause")
		changes := app.LiveActivities()[0].Changes
		if c := changes[len(changes)-1].Content; c.Status != "24:00" || c.Body != "Paused" || !c.Timer.IsZero() {
			t.Errorf("the paused activity shows %q, %q and a timer to %v, want 24:00, Paused and none", c.Status, c.Body, c.Timer)
		}
		app.Advance(time.Minute)
		app.Press("id:focus-resume")
		changes = app.LiveActivities()[0].Changes
		if c := changes[len(changes)-1].Content; !near(c.Timer, due.Add(time.Minute)) {
			t.Errorf("the activity resumed after a minute's pause counts to %v, want %v", c.Timer, due.Add(time.Minute))
		}

		app.Press("id:focus-finish")
		if a := app.LiveActivities(); len(a) != 1 || a[0].End == nil {
			t.Fatal("finishing the session did not end its activity")
		}

		// A session that runs out ends its activity too.
		app.Press("id:focus-start")
		app.Advance(25 * time.Minute)
		app.Find("id:focus-start")
		if a := app.LiveActivities(); len(a) != 2 || a[1].End == nil {
			t.Fatal("a session that ran out did not end its activity")
		}
	})
}

func TestFocusActivityAtLaunch(t *testing.T) {
	stored := focusing(t, seed(t, "en"))
	onPhones(t, func(t *testing.T, app *nsgotest.App) {
		a := app.LiveActivities()
		if len(a) != 1 || a[0].End != nil || !near(a[0].Changes[0].Content.Timer, t0.Add(20*time.Minute)) {
			t.Fatalf("a session under way at launch shows activities %+v, want one counting to %v", a, t0.Add(20*time.Minute))
		}
	}, nsgotest.Storage(stored))
}

// near reports whether t is within the second the test's steps take of
// want.
func near(t, want time.Time) bool { return t.Sub(want).Abs() < time.Second }
