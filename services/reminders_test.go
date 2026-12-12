package services

import (
	"slices"
	"testing"
	"time"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
)

// now is 08:00 on Tuesday 8 December 2026; weeks start on Monday.
var now = time.Date(2026, time.December, 8, 8, 0, 0, 0, time.UTC)

func at(day, hour int) time.Time { return time.Date(2026, time.December, day, hour, 0, 0, 0, time.UTC) }

// planned are the times plan reminds of each habit of d, by its ID.
func planned(d model.Data) map[string][]time.Time {
	out := map[string][]time.Time{}
	for _, n := range plan(locales.In("en"), d, model.DateOf(now), time.Monday, now) {
		h := n.ID[len(reminderPrefix) : len(n.ID)-len(":2026-12-08")]
		out[h] = append(out[h], n.At)
	}
	return out
}

func equal(a, b []time.Time) bool { return slices.EqualFunc(a, b, time.Time.Equal) }

func TestPlanReminders(t *testing.T) {
	created := model.DateOf(now).AddDays(-30)
	d := model.Data{Habits: []model.Habit{
		{ID: "read", Name: "Read", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 9}, Created: created},
		{ID: "early", Name: "Stretch", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 7}, Created: created},
		{ID: "run", Name: "Run", Period: model.Weekly, Target: 2, Reminder: &model.TimeOfDay{Hour: 18}, Created: created},
		{ID: "water", Name: "Water", Period: model.Daily, Target: 3, Created: created},
		{ID: "new", Name: "Journal", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 21}, Created: model.DateOf(now).AddDays(2)},
	}}
	got := planned(d)
	for id, want := range map[string][]time.Time{
		"read": {at(8, 9), at(9, 9), at(10, 9), at(11, 9), at(12, 9), at(13, 9), at(14, 9)},
		// Today's has passed, but stays until Stretch is checked in.
		"early": {at(8, 7), at(9, 7), at(10, 7), at(11, 7), at(12, 7), at(13, 7), at(14, 7)},
		"run":   {at(8, 18), at(9, 18), at(10, 18), at(11, 18), at(12, 18), at(13, 18), at(14, 18)},
		"water": nil,
		"new":   {at(10, 21), at(11, 21), at(12, 21), at(13, 21), at(14, 21)},
	} {
		if !equal(got[id], want) {
			t.Errorf("%s is reminded at %v, want %v", id, got[id], want)
		}
	}

	// Checking Read in today takes today's reminder away alone, and
	// completing Run this week takes this week's.
	d.CheckIns = []model.CheckIn{
		{HabitID: "read", Day: model.DateOf(now), At: now},
		{HabitID: "run", Day: model.DateOf(now).AddDays(-1), At: now.AddDate(0, 0, -1)},
		{HabitID: "run", Day: model.DateOf(now), At: now},
	}
	got = planned(d)
	if want := []time.Time{at(9, 9), at(10, 9), at(11, 9), at(12, 9), at(13, 9), at(14, 9)}; !equal(got["read"], want) {
		t.Errorf("after a check-in, Read is reminded at %v, want %v", got["read"], want)
	}
	if want := []time.Time{at(14, 18)}; !equal(got["run"], want) {
		t.Errorf("once complete this week, Run is reminded at %v, want next week's %v", got["run"], want)
	}

	// A reminder's new time moves its reminders.
	d.Habits[0].Reminder = &model.TimeOfDay{Hour: 20, Minute: 30}
	if got := planned(d)["read"]; len(got) != 6 || !got[0].Equal(at(9, 20).Add(30*time.Minute)) {
		t.Errorf("moved to 20:30, Read is reminded at %v", got)
	}
}

func TestPlanBody(t *testing.T) {
	d := model.Data{Habits: []model.Habit{
		{ID: "a", Name: "Water", Period: model.Daily, Target: 3, Reminder: &model.TimeOfDay{Hour: 9}, Created: model.DateOf(now)},
		{ID: "b", Name: "Run", Period: model.Weekly, Target: 2, Reminder: &model.TimeOfDay{Hour: 9}, Created: model.DateOf(now)},
		{ID: "c", Name: "Read", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 9}, Created: model.DateOf(now)},
	}}
	d.CheckIns = []model.CheckIn{{HabitID: "a", Day: model.DateOf(now), At: now}}
	want := map[string]string{"Water": "1/3 today", "Run": "0/2 this week", "Read": ""}
	for _, n := range plan(locales.In("en"), d, model.DateOf(now), time.Monday, now)[:3] {
		if n.Body != want[n.Title] {
			t.Errorf("%s's reminder says %q, want %q", n.Title, n.Body, want[n.Title])
		}
	}
}

func TestPlanKeepsWithinLimit(t *testing.T) {
	var d model.Data
	for i := range 20 {
		d.Habits = append(d.Habits, model.Habit{ID: string(rune('a' + i)), Name: "Habit", Period: model.Daily, Target: 1,
			Reminder: &model.TimeOfDay{Hour: 9}, Created: model.DateOf(now)})
	}
	d.Habits[0].Reminder = &model.TimeOfDay{Hour: 7}
	got := plan(locales.In("en"), d, model.DateOf(now), time.Monday, now)
	ahead := 0
	for i, n := range got {
		if n.At.After(now) {
			ahead++
		}
		if i > 0 && n.At.Before(got[i-1].At) {
			t.Fatalf("reminder %d comes at %v, before the one before it", i, n.At)
		}
	}
	// Today's past reminder does not count toward the limit.
	if ahead != reminderLimit || len(got) != reminderLimit+1 {
		t.Errorf("plan keeps %d reminders, %d to come, want %d to come and today's past one", len(got), ahead, reminderLimit)
	}
}
