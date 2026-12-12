package model

import (
	"time"
)

// CheckIn records doing a habit once.
type CheckIn struct {
	HabitID string `json:"habit"`
	// Day is the day it counts for: the day on the user's clock at At.
	Day Date      `json:"day"`
	At  time.Time `json:"at"`
}

// CheckIn records doing the habit with id at now.
func (d *Data) CheckIn(id string, now time.Time) error {
	if d.habitIndex(id) < 0 {
		return ErrNoHabit
	}
	d.CheckIns = append(d.CheckIns, CheckIn{HabitID: id, Day: DateOf(now), At: now})
	return nil
}

// UndoCheckIn removes the habit's latest check-in on day.
func (d *Data) UndoCheckIn(id string, day Date) error {
	for i := len(d.CheckIns) - 1; i >= 0; i-- {
		if c := d.CheckIns[i]; c.HabitID == id && c.Day == day {
			d.CheckIns = append(d.CheckIns[:i], d.CheckIns[i+1:]...)
			return nil
		}
	}
	return ErrNothingToUndo
}

// Count returns how many times the habit with id was checked in from day
// from through day to.
func (d Data) Count(id string, from, to Date) int {
	n := 0
	for _, c := range d.CheckIns {
		if c.HabitID == id && !c.Day.Before(from) && !to.Before(c.Day) {
			n++
		}
	}
	return n
}

// Due is a habit on the Today list.
type Due struct {
	Habit Habit
	// Done counts the check-ins of the habit's current period, its day or
	// its week, and Today those of today alone, which can be undone.
	Done, Today int
}

// Complete reports whether the habit met its target this period.
func (u Due) Complete() bool { return u.Done >= u.Habit.Target }

// Today returns the habits due today, in the order they were added: every
// daily habit, and the weekly ones not yet complete this week or checked in
// today. Weeks start on weekStart.
func (d Data) Today(today Date, weekStart time.Weekday) []Due {
	var due []Due
	for _, h := range d.Habits {
		if today.Before(h.Created) {
			continue
		}
		u := Due{Habit: h, Today: d.Count(h.ID, today, today)}
		u.Done = u.Today
		if h.Period == Weekly {
			u.Done = d.Count(h.ID, today.WeekOf(weekStart), today)
			if u.Complete() && u.Today == 0 {
				continue
			}
		}
		due = append(due, u)
	}
	return due
}
