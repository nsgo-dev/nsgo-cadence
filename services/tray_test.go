package services

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
)

// focusing is a model with a session of 25 minutes started at now, paused
// after focused when paused.
func focusing(focused time.Duration, paused bool) model.Data {
	f := model.FocusSession{ID: "f", Start: now, Length: 25 * time.Minute, Resumed: now}
	if paused {
		f.Elapsed, f.Resumed = focused, time.Time{}
	}
	return model.Data{Focus: []model.FocusSession{f}}
}

func TestTrayIcon(t *testing.T) {
	running := focusing(0, false)
	length := running.Focus[0].Length
	if g := glyphOf(model.Data{}, now); g.active {
		t.Errorf("at rest the icon shows %+v", g)
	}
	if g := glyphOf(focusing(5*time.Minute, true), now); !g.paused {
		t.Errorf("a paused session shows %+v", g)
	}
	// Each second of a session shows one of iconSteps wedges, the whole
	// disc first and still one in its last second, and each parses.
	steps := map[int]bool{}
	for s := time.Duration(0); s < length; s += time.Second {
		g := glyphOf(running, now.Add(s))
		if g.steps < 1 || g.steps > iconSteps {
			t.Fatalf("%v into the session the wedge is %d of %d steps", s, g.steps, iconSteps)
		}
		steps[g.steps] = true
	}
	if len(steps) != iconSteps {
		t.Errorf("a session shows %d wedges, want %d", len(steps), iconSteps)
	}
	for _, g := range []glyph{{}, {active: true, paused: true}, {active: true}, {active: true, steps: 1}, {active: true, steps: iconSteps / 2}, {active: true, steps: iconSteps/2 + 1}, {active: true, steps: iconSteps}} {
		if _, err := core.ParseSVG([]byte(g.svg())); err != nil {
			t.Errorf("the icon of %+v does not parse: %v\n%s", g, err, g.svg())
		}
	}
}

func TestTrayText(t *testing.T) {
	msgs := locales.In("en")
	d := focusing(0, false)
	d.Habits = []model.Habit{{ID: "read", Name: "Read"}}
	for _, c := range []struct {
		name           string
		d              model.Data
		at             time.Time
		title, tooltip string
	}{
		{"at rest", model.Data{}, now, "", "Cadence"},
		{"running", focusing(0, false), now.Add(90*time.Second + time.Millisecond), "23:30", "Focus · 23:30 left"},
		{"paused", focusing(5*time.Minute, true), now.Add(time.Hour), "20:00", "Focus · Paused"},
		{"tied to a habit", func() model.Data { d.Focus[0].HabitID = "read"; return d }(), now, "25:00", "Read · 25:00 left"},
	} {
		if title, tooltip := trayText(msgs, c.d, c.at); title != c.title || tooltip != c.tooltip {
			t.Errorf("%s, the tray shows %q and %q, want %q and %q", c.name, title, tooltip, c.title, c.tooltip)
		}
	}
}
