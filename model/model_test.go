package model

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

var start = Date{2026, time.December, 1} // a Tuesday

func at(d Date, hour int) time.Time {
	return time.Date(d.Year, d.Month, d.Day, hour, 0, 0, 0, time.Local)
}

func addHabit(t *testing.T, d *Data, h Habit) Habit {
	t.Helper()
	h, err := d.AddHabit(h, start)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func checkIn(t *testing.T, d *Data, id string, days ...Date) {
	t.Helper()
	for _, day := range days {
		if err := d.CheckIn(id, at(day, 9)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHabitEditing(t *testing.T) {
	var d Data
	if _, err := d.AddHabit(Habit{Name: "  ", Period: Daily, Target: 1}, start); !errors.Is(err, ErrName) {
		t.Errorf("adding a habit without a name fails with %v, want ErrName", err)
	}
	if _, err := d.AddHabit(Habit{Name: "Read", Period: Daily}, start); !errors.Is(err, ErrTarget) {
		t.Errorf("adding a habit without a target fails with %v, want ErrTarget", err)
	}
	if _, err := d.AddHabit(Habit{Name: "Read", Period: Daily, Target: 1, Reminder: &TimeOfDay{24, 0}}, start); !errors.Is(err, ErrReminder) {
		t.Errorf("adding a habit reminded at 24:00 fails with %v, want ErrReminder", err)
	}
	h := addHabit(t, &d, Habit{Name: " Read ", Icon: "book", Color: "blue", Period: Daily, Target: 1, Reminder: &TimeOfDay{21, 30}})
	if h.ID == "" || h.Name != "Read" || h.Created != start {
		t.Fatalf("added %+v, want an ID, the trimmed name and today as created", h)
	}

	h.Name, h.Period, h.Target, h.Created = "Run", Weekly, 3, Date{}
	if err := d.UpdateHabit(h); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Habit(h.ID); got.Name != "Run" || got.Target != 3 || got.Created != start {
		t.Errorf("updated to %+v, want Run three times a week, still created on %v", got, start)
	}

	focus, _ := d.StartFocus(h.ID, 25*time.Minute, at(start, 10))
	checkIn(t, &d, h.ID, start)
	if err := d.DeleteHabit(h.ID); err != nil {
		t.Fatal(err)
	}
	if len(d.Habits) != 0 || len(d.CheckIns) != 0 {
		t.Errorf("deleting left %v and %v, want no habit and no check-in", d.Habits, d.CheckIns)
	}
	if s, _ := d.ActiveFocus(); s.ID != focus.ID || s.HabitID != "" {
		t.Errorf("deleting left the focus session %+v, want it kept and untied", s)
	}
	if err := d.DeleteHabit(h.ID); !errors.Is(err, ErrNoHabit) {
		t.Errorf("deleting it again fails with %v, want ErrNoHabit", err)
	}
}

func TestCheckInAndUndo(t *testing.T) {
	var d Data
	water := addHabit(t, &d, Habit{Name: "Water", Period: Daily, Target: 2})
	checkIn(t, &d, water.ID, start, start)
	if n := d.Count(water.ID, start, start); n != 2 {
		t.Fatalf("checked in %d times, want 2", n)
	}
	if err := d.UndoCheckIn(water.ID, start); err != nil {
		t.Fatal(err)
	}
	if n := d.Count(water.ID, start, start); n != 1 {
		t.Errorf("after an undo, checked in %d times, want 1", n)
	}
	if err := d.UndoCheckIn(water.ID, start.AddDays(1)); !errors.Is(err, ErrNothingToUndo) {
		t.Errorf("undoing a day without check-ins fails with %v, want ErrNothingToUndo", err)
	}
	if err := d.CheckIn("missing", at(start, 9)); !errors.Is(err, ErrNoHabit) {
		t.Errorf("checking in a missing habit fails with %v, want ErrNoHabit", err)
	}
}

func TestTodayListsDueHabits(t *testing.T) {
	var d Data
	read := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1})
	gym := addHabit(t, &d, Habit{Name: "Gym", Period: Weekly, Target: 2})
	swim := addHabit(t, &d, Habit{Name: "Swim", Period: Weekly, Target: 1})
	checkIn(t, &d, gym.ID, start, start.AddDays(1)) // Tuesday and Wednesday
	checkIn(t, &d, swim.ID, start.AddDays(2))       // Thursday

	thursday := start.AddDays(2)
	due := d.Today(thursday, time.Monday)
	if len(due) != 2 || due[0].Habit.ID != read.ID || due[1].Habit.ID != swim.ID {
		t.Fatalf("Thursday lists %v, want Read and Swim: Gym met its week on Wednesday", due)
	}
	if !due[1].Complete() || due[1].Today != 1 || due[0].Complete() {
		t.Errorf("Thursday lists %+v, want Swim complete and undoable, Read to do", due)
	}
	sunday := start.AddDays(5)
	if due := d.Today(sunday, time.Monday); len(due) != 1 {
		t.Errorf("Sunday lists %d habits, want only Read", len(due))
	}
	if due := d.Today(sunday, time.Sunday); len(due) != 3 {
		t.Errorf("Sunday in weeks from Sunday lists %d habits, want all 3", len(due))
	}
	if due := d.Today(start.AddDays(-1), time.Monday); len(due) != 0 {
		t.Errorf("the day before they were created lists %d habits, want none", len(due))
	}
}

func TestDailyStreaks(t *testing.T) {
	var d Data
	h := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1})
	// Days 0-3, then a gap, then 5-6: the longest run is 4 days.
	checkIn(t, &d, h.ID, start, start.AddDays(1), start.AddDays(2), start.AddDays(3), start.AddDays(5), start.AddDays(6))
	for _, c := range []struct {
		today Date
		want  Streak
	}{
		{start.AddDays(6), Streak{Current: 2, Longest: 4}},
		{start.AddDays(7), Streak{Current: 2, Longest: 4}}, // today is not over yet
		{start.AddDays(8), Streak{Current: 0, Longest: 4}}, // yesterday was missed
		{start.AddDays(2), Streak{Current: 3, Longest: 4}},
	} {
		if got := d.Streak(h.ID, c.today, time.Monday); got != c.want {
			t.Errorf("on %v the streak is %+v, want %+v", c.today, got, c.want)
		}
	}
}

func TestStreakNeedsTheDailyTarget(t *testing.T) {
	var d Data
	h := addHabit(t, &d, Habit{Name: "Water", Period: Daily, Target: 2})
	checkIn(t, &d, h.ID, start, start, start.AddDays(1), start.AddDays(2), start.AddDays(2))
	if got := d.Streak(h.ID, start.AddDays(2), time.Monday); got != (Streak{Current: 1, Longest: 1}) {
		t.Errorf("the streak is %+v, want 1 and 1: the second day fell short", got)
	}
}

func TestWeeklyTargets(t *testing.T) {
	var d Data
	h := addHabit(t, &d, Habit{Name: "Gym", Period: Weekly, Target: 2})
	monday := start.AddDays(-1)
	// Weeks from Monday: twice in weeks 0, 1 and 3, once in week 2.
	checkIn(t, &d, h.ID,
		start, start.AddDays(4),
		monday.AddDays(7), monday.AddDays(13),
		monday.AddDays(15),
		monday.AddDays(21), monday.AddDays(22))

	if got := d.Streak(h.ID, monday.AddDays(23), time.Monday); got != (Streak{Current: 1, Longest: 2}) {
		t.Errorf("in week 3 the streak is %+v weeks, want 1 and 2", got)
	}
	if got := d.Streak(h.ID, monday.AddDays(29), time.Monday); got != (Streak{Current: 1, Longest: 2}) {
		t.Errorf("early in week 4 the streak is %+v weeks, want 1 and 2", got)
	}
	// Weeks from Sunday move the 13th day's check-in, a Sunday, into week
	// 2, which leaves week 1 short.
	if got := d.Streak(h.ID, monday.AddDays(23), time.Sunday); got != (Streak{Current: 2, Longest: 2}) {
		t.Errorf("in weeks from Sunday the streak is %+v weeks, want 2 and 2", got)
	}
	if got := d.Completion(h.ID, monday, monday.AddDays(23), time.Monday); got != (Rate{Met: 3, Due: 4}) {
		t.Errorf("completion through week 3 is %+v, want 3 of 4 weeks", got)
	}
}

func TestStatistics(t *testing.T) {
	var d Data
	read := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1})
	water := addHabit(t, &d, Habit{Name: "Water", Period: Daily, Target: 2})
	checkIn(t, &d, read.ID, start, start.AddDays(1), start.AddDays(3))
	checkIn(t, &d, water.ID, start, start, start.AddDays(1))

	byDay := d.CheckInsByDay("", start, start.AddDays(3))
	if len(byDay) != 3 || byDay[start] != 3 || byDay[start.AddDays(1)] != 2 || byDay[start.AddDays(3)] != 1 {
		t.Errorf("check-ins by day are %v, want 3, 2 and 1", byDay)
	}
	if byDay := d.CheckInsByDay(water.ID, start.AddDays(1), start.AddDays(9)); len(byDay) != 1 || byDay[start.AddDays(1)] != 1 {
		t.Errorf("Water's check-ins from the second day are %v, want 1 on that day", byDay)
	}

	// Read met 3 of the 4 days through the fourth; the fifth has not met
	// it yet and does not count.
	if got := d.Completion(read.ID, start.AddDays(-30), start.AddDays(4), time.Monday); got != (Rate{Met: 3, Due: 4}) || got.Fraction() != 0.75 {
		t.Errorf("Read's completion is %+v, want 3 of 4", got)
	}
	if got := d.Completion(water.ID, start, start.AddDays(1), time.Monday); got != (Rate{Met: 1, Due: 1}) {
		t.Errorf("Water's completion on its second, unmet, day is %+v, want 1 of 1", got)
	}
	if (Rate{}).Fraction() != 0 {
		t.Error("an empty rate is not 0")
	}

	s, _ := d.StartFocus("", 25*time.Minute, at(start, 10))
	d.FinishFocus(s.Start.Add(25 * time.Minute))
	d.StartFocus("", 25*time.Minute, at(start.AddDays(1), 10))
	focus := d.FocusByDay(start, start.AddDays(1), at(start.AddDays(1), 10).Add(10*time.Minute))
	if len(focus) != 2 || focus[start] != 25*time.Minute || focus[start.AddDays(1)] != 10*time.Minute {
		t.Errorf("focus by day is %v, want 25 minutes and the running session's 10", focus)
	}
}

func TestFocusSession(t *testing.T) {
	var d Data
	read := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1})
	t0 := at(start, 10)
	if _, err := d.StartFocus(read.ID, 0, t0); !errors.Is(err, ErrFocusLength) {
		t.Errorf("starting an empty session fails with %v, want ErrFocusLength", err)
	}
	if _, err := d.StartFocus(read.ID, 25*time.Minute, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := d.StartFocus("", 25*time.Minute, t0); !errors.Is(err, ErrFocusRunning) {
		t.Errorf("starting a second session fails with %v, want ErrFocusRunning", err)
	}
	if err := d.PauseFocus(t0.Add(10 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := d.PauseFocus(t0.Add(11 * time.Minute)); !errors.Is(err, ErrFocusPaused) {
		t.Errorf("pausing twice fails with %v, want ErrFocusPaused", err)
	}
	s, _ := d.ActiveFocus()
	if !s.Paused() || s.Remaining(t0.Add(time.Hour)) != 15*time.Minute {
		t.Errorf("paused after 10 minutes, the session has %v left, want 15 minutes", s.Remaining(t0.Add(time.Hour)))
	}
	if d.Settle(t0.Add(time.Hour)) {
		t.Error("a paused session settled")
	}
	if err := d.ResumeFocus(t0.Add(20 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if due, _ := d.Focus[0].Due(); !due.Equal(t0.Add(35 * time.Minute)) {
		t.Errorf("the session is due at %v, want 35 minutes after it started", due)
	}
	if err := d.FinishFocus(t0.Add(30 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if s := d.Focus[0]; s.Elapsed != 20*time.Minute || s.Running() || s.Paused() {
		t.Errorf("finished early, the session is %+v, want 20 minutes focused and ended", s)
	}
	if d.Count(read.ID, start, start) != 1 {
		t.Error("finishing a session tied to Read did not check it in")
	}
	if err := d.FinishFocus(t0.Add(time.Hour)); !errors.Is(err, ErrNoFocus) {
		t.Errorf("finishing with no session fails with %v, want ErrNoFocus", err)
	}
}

func TestSettleFinishesWhenTimeRunsOut(t *testing.T) {
	var d Data
	read := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1})
	t0 := at(start, 23).Add(50 * time.Minute)
	d.StartFocus(read.ID, 25*time.Minute, t0)
	if d.Settle(t0.Add(24 * time.Minute)) {
		t.Fatal("the session settled a minute early")
	}
	if !d.Settle(t0.Add(10 * time.Hour)) {
		t.Fatal("the session did not settle after it ran out")
	}
	s := d.Focus[0]
	if !s.Ended.Equal(t0.Add(25*time.Minute)) || s.Elapsed != 25*time.Minute {
		t.Errorf("the session ended at %v after %v, want when it ran out after 25 minutes", s.Ended, s.Elapsed)
	}
	if d.Count(read.ID, start.AddDays(1), start.AddDays(1)) != 1 {
		t.Error("the check-in does not count for the day the session ran out on")
	}
}

func TestDataRoundTripsThroughJSON(t *testing.T) {
	var d Data
	h := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1, Reminder: &TimeOfDay{7, 5}})
	checkIn(t, &d, h.ID, start)
	d.StartFocus(h.ID, 25*time.Minute, at(start, 10))
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var got Data
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Habits[0].Created != start || *got.Habits[0].Reminder != (TimeOfDay{7, 5}) || got.CheckIns[0].Day != start {
		t.Errorf("read back %s as %+v", b, got)
	}
	if s, ok := got.ActiveFocus(); !ok || !s.Running() || s.Remaining(at(start, 10).Add(time.Minute)) != 24*time.Minute {
		t.Errorf("read back the focus session as %+v", s)
	}
}

func TestCloneSharesNothing(t *testing.T) {
	var d Data
	h := addHabit(t, &d, Habit{Name: "Read", Period: Daily, Target: 1, Reminder: &TimeOfDay{7, 0}})
	c := d.Clone()
	c.Habits[0].Reminder.Hour = 8
	c.CheckIn(h.ID, at(start, 9))
	if d.Habits[0].Reminder.Hour != 7 || len(d.CheckIns) != 0 {
		t.Error("changing a clone changed the original")
	}
}
