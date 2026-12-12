package store

import (
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/model"
)

// t0 is 22:00 on a Tuesday.
var t0 = time.Date(2026, time.December, 1, 22, 0, 0, 0, time.UTC)

// disk is a storage backend that outlives the apps that use it, as the
// device's storage does.
type disk map[string]string

func (d disk) Load() (map[string]string, error) { return maps.Clone(d), nil }

func (d disk) Write(c core.StorageChange) {
	switch c.Op {
	case core.StorageSet:
		d[c.Key] = c.Value
	case core.StorageRemove:
		delete(d, c.Key)
	case core.StorageClear:
		clear(d)
	}
}

// app is one run of the app: a graph on the test's goroutine.
type app struct {
	t     *testing.T
	clock *core.ManualClock
	cx    *core.Scope
	posts []func()
}

func launch(t *testing.T, d disk, clock *core.ManualClock) *app {
	a := &app{t: t, clock: clock}
	a.cx = core.NewRoot(core.RootOptions{
		Clock:   clock,
		Post:    func(fn func()) { a.posts = append(a.posts, fn) },
		Storage: core.NewStore(d),
	})
	t.Cleanup(a.quit)
	return a
}

// advance moves the clock and runs what came due.
func (a *app) advance(d time.Duration) {
	a.clock.Advance(d)
	for len(a.posts) > 0 {
		fn := a.posts[0]
		a.posts = a.posts[1:]
		fn()
	}
}

func (a *app) quit() { a.cx.Dispose() }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestChangesPersist(t *testing.T) {
	d := disk{}
	a := launch(t, d, core.NewManualClock(t0))
	s := New(a.cx)
	h, err := s.AddHabit(model.Habit{Name: "Read", Icon: "book", Color: "blue", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 21}})
	must(t, err)
	must(t, s.CheckIn(h.ID))
	a.quit()

	if !strings.HasPrefix(d[key], `{"version":1,`) {
		t.Errorf("the storage holds %s, want versioned JSON", d[key])
	}
	s = New(launch(t, d, core.NewManualClock(t0.Add(time.Hour))).cx)
	if got := s.Data(); len(got.Habits) != 1 || got.Habits[0].Name != "Read" || *got.Habits[0].Reminder != *h.Reminder || len(got.CheckIns) != 1 {
		t.Errorf("after a restart the model is %+v, want Read checked in once", got)
	}
}

func TestSignalsFollowChanges(t *testing.T) {
	a := launch(t, disk{}, core.NewManualClock(t0))
	s := New(a.cx)
	h, _ := s.AddHabit(model.Habit{Name: "Read", Period: model.Daily, Target: 1})
	var done []int
	a.cx.Effect(func() {
		due := s.Due()
		done = append(done, due[0].Done)
	})
	must(t, s.CheckIn(h.ID))
	must(t, s.UndoCheckIn(h.ID))
	if len(done) != 3 || done[0] != 0 || done[1] != 1 || done[2] != 0 {
		t.Errorf("Today's count ran %v, want 0, 1 and 0", done)
	}

	var days []model.Date
	a.cx.Effect(func() { days = append(days, s.Today()) })
	a.advance(3 * time.Hour)
	if len(days) != 2 || days[1] != model.DateOf(t0.Add(3*time.Hour)) {
		t.Errorf("Today ran %v, want the next day after midnight", days)
	}
}

func TestFocusSurvivesARestart(t *testing.T) {
	d := disk{}
	a := launch(t, d, core.NewManualClock(t0))
	s := New(a.cx)
	h, _ := s.AddHabit(model.Habit{Name: "Read", Period: model.Daily, Target: 1})
	must(t, s.StartFocus(h.ID, 25*time.Minute))
	a.advance(5 * time.Minute)
	must(t, s.PauseFocus())
	a.quit()

	// Paused through the restart, the session keeps its 20 minutes.
	a = launch(t, d, core.NewManualClock(t0.Add(time.Hour)))
	s = New(a.cx)
	f, ok := s.Data().ActiveFocus()
	if !ok || !f.Paused() || f.Remaining(a.clock.Now()) != 20*time.Minute {
		t.Fatalf("after a restart the session is %+v, want paused with 20 minutes left", f)
	}
	must(t, s.ResumeFocus())
	a.advance(5 * time.Minute)
	a.quit()

	// Running through the restart, it counts the time the app was closed.
	a = launch(t, d, core.NewManualClock(t0.Add(time.Hour+10*time.Minute)))
	s = New(a.cx)
	if f, _ := s.Data().ActiveFocus(); !f.Running() || f.Remaining(a.clock.Now()) != 10*time.Minute {
		t.Fatalf("after a second restart the session has %v left, want 10 minutes", f.Remaining(a.clock.Now()))
	}
	a.advance(10 * time.Minute)
	if _, ok := s.Data().ActiveFocus(); ok {
		t.Error("the session ran on after its time ran out")
	}
	if got := s.Due()[0]; !got.Complete() {
		t.Error("the session that ran out did not check Read in")
	}
	if got := s.Streak(h.ID); got != (model.Streak{Current: 1, Longest: 1}) {
		t.Errorf("Read's streak is %+v, want 1 day", got)
	}
}

func TestFocusThatRanOutWhileClosed(t *testing.T) {
	d := disk{}
	a := launch(t, d, core.NewManualClock(t0))
	s := New(a.cx)
	h, _ := s.AddHabit(model.Habit{Name: "Read", Period: model.Daily, Target: 1})
	must(t, s.StartFocus(h.ID, 25*time.Minute))
	a.quit()

	s = New(launch(t, d, core.NewManualClock(t0.Add(10*time.Hour))).cx)
	data := s.Data()
	if _, ok := data.ActiveFocus(); ok {
		t.Fatal("a session that ran out while the app was closed is still under way")
	}
	if f := data.Focus[0]; !f.Ended.Equal(t0.Add(25 * time.Minute)) {
		t.Errorf("the session ended at %v, want when it ran out", f.Ended)
	}
	if len(data.CheckIns) != 1 || data.CheckIns[0].Day != model.DateOf(t0) {
		t.Errorf("the check-ins are %+v, want one on the day the session ran out", data.CheckIns)
	}
}

func TestMigratesOlderVersions(t *testing.T) {
	// Version 1 of this test's model called a habit's name its title.
	d := disk{key: `{"version":1,"value":{"habits":[{"id":"a","title":"Read","period":"day","target":1,"created":"2026-12-01"}],"checkIns":[],"focus":[]}}`}
	rename := func(data json.RawMessage) (json.RawMessage, error) {
		var v struct {
			Habits []map[string]any `json:"habits"`
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}
		for _, h := range v.Habits {
			h["name"] = h["title"]
			delete(h, "title")
		}
		return json.Marshal(v)
	}
	a := launch(t, d, core.NewManualClock(t0))
	s := newStore(a.cx, []migration{rename})
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	if got := s.Data().Habits; len(got) != 1 || got[0].Name != "Read" {
		t.Fatalf("migrated the habits to %+v, want Read", got)
	}
	must(t, s.CheckIn("a"))
	if !strings.HasPrefix(d[key], `{"version":2,`) {
		t.Errorf("the storage holds %s, want version 2 after a change", d[key])
	}
}

func TestKeepsANewerVersion(t *testing.T) {
	newer := `{"version":9,"value":{}}`
	d := disk{key: newer}
	s := New(launch(t, d, core.NewManualClock(t0)).cx)
	if s.Err() == nil {
		t.Fatal("a newer version read without an error")
	}
	if _, err := s.AddHabit(model.Habit{Name: "Read", Period: model.Daily, Target: 1}); err == nil {
		t.Error("a change was kept over a newer version")
	}
	if d[key] != newer {
		t.Errorf("the storage holds %s, want the newer version untouched", d[key])
	}
}

func TestRefusesInvalidChanges(t *testing.T) {
	d := disk{}
	s := New(launch(t, d, core.NewManualClock(t0)).cx)
	if _, err := s.AddHabit(model.Habit{Period: model.Daily, Target: 1}); !errors.Is(err, model.ErrName) {
		t.Errorf("adding a habit without a name fails with %v, want model.ErrName", err)
	}
	if len(d) != 0 {
		t.Errorf("a refused change wrote %v", d)
	}
}
