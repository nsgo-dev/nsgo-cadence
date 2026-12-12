// Package model holds Cadence's habits, check-ins, focus sessions, streaks
// and statistics in plain Go. It imports nothing from NSGo, so its rules are
// tested without a screen, and it never reads the clock: callers pass the
// time, which keeps every rule repeatable.
package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
)

// Data is everything Cadence keeps. Its methods change it in place, so a
// caller that shares a value with readers changes a Clone.
type Data struct {
	Habits   []Habit        `json:"habits"`
	CheckIns []CheckIn      `json:"checkIns"`
	Focus    []FocusSession `json:"focus"`
}

// Errors the rules refuse a change with.
var (
	ErrName           = errors.New("model: a habit needs a name")
	ErrTarget         = errors.New("model: a target is at least once a period")
	ErrPeriod         = errors.New("model: a habit repeats by the day or the week")
	ErrReminder       = errors.New("model: a reminder is a time of day")
	ErrNoHabit        = errors.New("model: no such habit")
	ErrNothingToUndo  = errors.New("model: the habit has no check-in that day")
	ErrFocusRunning   = errors.New("model: a focus session is already under way")
	ErrNoFocus        = errors.New("model: no focus session is under way")
	ErrFocusLength    = errors.New("model: a focus session lasts longer than zero")
	ErrFocusPaused    = errors.New("model: the focus session is paused")
	ErrFocusNotPaused = errors.New("model: the focus session is not paused")
)

// Clone returns a copy of d that shares nothing with it.
func (d Data) Clone() Data {
	c := Data{
		Habits:   slices.Clone(d.Habits),
		CheckIns: slices.Clone(d.CheckIns),
		Focus:    slices.Clone(d.Focus),
	}
	for i, h := range c.Habits {
		if h.Reminder != nil {
			r := *h.Reminder
			c.Habits[i].Reminder = &r
		}
	}
	return c
}

// NewID returns a random identifier for a habit or a focus session.
func NewID() string {
	var b [8]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
