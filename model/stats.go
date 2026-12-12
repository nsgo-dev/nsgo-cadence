package model

import (
	"time"
)

// Streak is a habit's run of periods in a row that met its target, counted
// in its Period: days for a daily habit, weeks for a weekly one.
type Streak struct {
	// Current ends with the current period, or with the one before while
	// the current one is not yet met.
	Current, Longest int
}

// periods counts the habit's check-ins by the first day of their period.
func (d Data) periods(h Habit, weekStart time.Weekday) map[Date]int {
	counts := map[Date]int{}
	for _, c := range d.CheckIns {
		if c.HabitID == h.ID {
			counts[periodOf(h, c.Day, weekStart)]++
		}
	}
	return counts
}

func periodOf(h Habit, day Date, weekStart time.Weekday) Date {
	if h.Period == Weekly {
		return day.WeekOf(weekStart)
	}
	return day
}

func periodDays(h Habit) int {
	if h.Period == Weekly {
		return 7
	}
	return 1
}

// Streak returns the habit's current and longest streaks as of today.
func (d Data) Streak(id string, today Date, weekStart time.Weekday) Streak {
	h, ok := d.Habit(id)
	if !ok {
		return Streak{}
	}
	counts := d.periods(h, weekStart)
	met := func(p Date) bool { return counts[p] >= h.Target }
	step := periodDays(h)

	var s Streak
	for p := range counts {
		// Count each run once, from its first period.
		if !met(p) || met(p.AddDays(-step)) {
			continue
		}
		n := 0
		for q := p; met(q); q = q.AddDays(step) {
			n++
		}
		s.Longest = max(s.Longest, n)
	}
	p := periodOf(h, today, weekStart)
	if !met(p) {
		p = p.AddDays(-step)
	}
	for ; met(p); p = p.AddDays(-step) {
		s.Current++
	}
	return s
}

// CheckInsByDay counts the check-ins of each day from from through to, of
// the habit with id or, when id is "", of every habit. Days without one
// are left out.
func (d Data) CheckInsByDay(id string, from, to Date) map[Date]int {
	counts := map[Date]int{}
	for _, c := range d.CheckIns {
		if (id == "" || c.HabitID == id) && !c.Day.Before(from) && !to.Before(c.Day) {
			counts[c.Day]++
		}
	}
	return counts
}

// Rate is how many of a habit's periods met its target.
type Rate struct {
	Met, Due int
}

// Fraction returns Met as a fraction of Due, 0 when none were due.
func (r Rate) Fraction() float64 {
	if r.Due == 0 {
		return 0
	}
	return float64(r.Met) / float64(r.Due)
}

// Completion returns how many of the habit's periods from from through
// today met its target, counting none before it was created. The current
// period counts once it is met, since it is not over yet.
func (d Data) Completion(id string, from, today Date, weekStart time.Weekday) Rate {
	h, ok := d.Habit(id)
	if !ok {
		return Rate{}
	}
	if from.Before(h.Created) {
		from = h.Created
	}
	counts := d.periods(h, weekStart)
	step := periodDays(h)
	current := periodOf(h, today, weekStart)
	var r Rate
	for p := periodOf(h, from, weekStart); !current.Before(p); p = p.AddDays(step) {
		met := counts[p] >= h.Target
		if p == current && !met {
			break
		}
		r.Due++
		if met {
			r.Met++
		}
	}
	return r
}

// FocusByDay returns the time focused on each day from from through to, as
// of now, by the day each session started on. Days without focus are left
// out.
func (d Data) FocusByDay(from, to Date, now time.Time) map[Date]time.Duration {
	focus := map[Date]time.Duration{}
	for _, s := range d.Focus {
		day := DateOf(s.Start)
		if f := s.Focused(now); f > 0 && !day.Before(from) && !to.Before(day) {
			focus[day] += f
		}
	}
	return focus
}
