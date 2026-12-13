package services

import (
	"strings"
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

func TestTrayIconParses(t *testing.T) {
	icons := map[string]bool{}
	check := func(name string, d model.Data, at time.Time) string {
		t.Helper()
		src := iconSVG(d, at)
		if _, err := core.ParseSVG([]byte(src)); err != nil {
			t.Fatalf("the icon %s does not parse: %v\n%s", name, err, src)
		}
		icons[src] = true
		return src
	}
	check("at rest", model.Data{}, now)
	check("paused", focusing(5*time.Minute, true), now)
	// Each second of a session draws one of iconSteps wedges, the
	// whole disc first, and still one in its last second.
	running := focusing(0, false)
	for s := time.Duration(0); s < 25*time.Minute; s += time.Second {
		if src := check("running", running, now.Add(s)); !strings.Contains(src, "currentColor\"/></svg>") {
			t.Fatalf("%v into the session the icon draws no wedge:\n%s", s, src)
		}
	}
	if want := 2 + iconSteps; len(icons) != want {
		t.Errorf("the tray draws %d icons, want %d", len(icons), want)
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
