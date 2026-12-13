package model

import (
	"time"
)

// FocusLength is how long a session focuses for unless the user picks
// another length.
const FocusLength = 25 * time.Minute

// FocusSession is a Pomodoro-style focus session. It keeps when it ran,
// never a counter that ticks, so the time left survives a restart: it is
// worked out from the clock whenever it is read.
type FocusSession struct {
	ID string `json:"id"`
	// HabitID is the habit that finishing the session checks in; "" for
	// none.
	HabitID string `json:"habit,omitempty"`
	// Start is when the session began, and Length how long it was set to
	// focus for.
	Start  time.Time     `json:"start"`
	Length time.Duration `json:"length"`
	// Elapsed is the time focused before Resumed, or in all once Ended.
	Elapsed time.Duration `json:"elapsed"`
	// Resumed is when the session last started or resumed running; zero
	// while it is paused or after it ended.
	Resumed time.Time `json:"resumed,omitzero"`
	Ended   time.Time `json:"ended,omitzero"`
}

// Running reports whether the session's time is going down.
func (s FocusSession) Running() bool { return s.Ended.IsZero() && !s.Resumed.IsZero() }

// Paused reports whether the session waits to be resumed.
func (s FocusSession) Paused() bool { return s.Ended.IsZero() && s.Resumed.IsZero() }

// Focused returns how long the session has been focused at now, at most
// its Length.
func (s FocusSession) Focused(now time.Time) time.Duration {
	e := s.Elapsed
	if s.Running() {
		e += max(now.Sub(s.Resumed), 0)
	}
	return min(e, s.Length)
}

// Remaining returns how much of the session is left at now.
func (s FocusSession) Remaining(now time.Time) time.Duration { return s.Length - s.Focused(now) }

// Due returns when a running session runs out of time.
func (s FocusSession) Due() (time.Time, bool) {
	if !s.Running() {
		return time.Time{}, false
	}
	return s.Resumed.Add(s.Length - s.Elapsed), true
}

// ActiveFocus returns the session under way, running or paused.
func (d Data) ActiveFocus() (FocusSession, bool) {
	if i := d.activeIndex(); i >= 0 {
		return d.Focus[i], true
	}
	return FocusSession{}, false
}

func (d Data) activeIndex() int {
	if n := len(d.Focus); n > 0 && d.Focus[n-1].Ended.IsZero() {
		return n - 1
	}
	return -1
}

// StartFocus starts a session of length at now, tied to the habit with
// habitID, or to none when it is "".
func (d *Data) StartFocus(habitID string, length time.Duration, now time.Time) (FocusSession, error) {
	if d.activeIndex() >= 0 {
		return FocusSession{}, ErrFocusRunning
	}
	if length <= 0 {
		return FocusSession{}, ErrFocusLength
	}
	if habitID != "" && d.habitIndex(habitID) < 0 {
		return FocusSession{}, ErrNoHabit
	}
	s := FocusSession{ID: NewID(), HabitID: habitID, Start: now, Length: length, Resumed: now}
	d.Focus = append(d.Focus, s)
	return s, nil
}

// PauseFocus pauses the running session at now.
func (d *Data) PauseFocus(now time.Time) error {
	s, err := d.active()
	if err != nil {
		return err
	}
	if !s.Running() {
		return ErrFocusPaused
	}
	s.Elapsed = s.Focused(now)
	s.Resumed = time.Time{}
	return nil
}

// ResumeFocus resumes the paused session at now.
func (d *Data) ResumeFocus(now time.Time) error {
	s, err := d.active()
	if err != nil {
		return err
	}
	if !s.Paused() {
		return ErrFocusNotPaused
	}
	s.Resumed = now
	return nil
}

// FinishFocus ends the session under way at now, early or not, and checks
// in the habit it is tied to.
func (d *Data) FinishFocus(now time.Time) error {
	s, err := d.active()
	if err != nil {
		return err
	}
	d.finish(s, now)
	return nil
}

// Settle finishes a running session whose time ran out by now, as of the
// moment it ran out, and reports whether it did. Call it when the time is
// due, and on launch for a session that ran out while the app was closed.
func (d *Data) Settle(now time.Time) bool {
	s, err := d.active()
	if err != nil {
		return false
	}
	due, ok := s.Due()
	if !ok || now.Before(due) {
		return false
	}
	d.finish(s, due)
	return true
}

func (d *Data) active() (*FocusSession, error) {
	i := d.activeIndex()
	if i < 0 {
		return nil, ErrNoFocus
	}
	return &d.Focus[i], nil
}

func (d *Data) finish(s *FocusSession, at time.Time) {
	s.Elapsed = s.Focused(at)
	s.Resumed = time.Time{}
	s.Ended = at
	if s.HabitID != "" {
		// A habit deleted since unties its sessions, so it exists.
		d.CheckIn(s.HabitID, at)
	}
}
