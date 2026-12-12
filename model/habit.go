package model

import (
	"slices"
	"strings"
)

// Period is how often a habit's target repeats.
type Period string

const (
	Daily  Period = "day"
	Weekly Period = "week"
)

// Habit is something the user wants to do a number of times a day or a
// week.
type Habit struct {
	ID string `json:"id"`
	// Name is the user's own words.
	Name string `json:"name"`
	// Icon and Color name one of the choices the habit editor offers;
	// each look draws them its own way.
	Icon  string `json:"icon"`
	Color string `json:"color"`
	// Target is how many check-ins complete each Period.
	Period Period `json:"period"`
	Target int    `json:"target"`
	// Reminder is when to remind the user on a day the habit is due; nil
	// for no reminder.
	Reminder *TimeOfDay `json:"reminder,omitempty"`
	// Created is the day the habit was added, before which it is not due.
	Created Date `json:"created"`
}

// TimeOfDay is a time on any day's clock.
type TimeOfDay struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

func (h Habit) validate() error {
	switch {
	case strings.TrimSpace(h.Name) == "":
		return ErrName
	case h.Period != Daily && h.Period != Weekly:
		return ErrPeriod
	case h.Target < 1:
		return ErrTarget
	case h.Reminder != nil && (h.Reminder.Hour < 0 || h.Reminder.Hour > 23 || h.Reminder.Minute < 0 || h.Reminder.Minute > 59):
		return ErrReminder
	}
	return nil
}

// Habit returns the habit with id.
func (d Data) Habit(id string) (Habit, bool) {
	i := d.habitIndex(id)
	if i < 0 {
		return Habit{}, false
	}
	return d.Habits[i], true
}

func (d Data) habitIndex(id string) int {
	return slices.IndexFunc(d.Habits, func(h Habit) bool { return h.ID == id })
}

// AddHabit adds h, created today, and returns it with its new ID.
func (d *Data) AddHabit(h Habit, today Date) (Habit, error) {
	h.Name = strings.TrimSpace(h.Name)
	if err := h.validate(); err != nil {
		return Habit{}, err
	}
	h.ID = NewID()
	h.Created = today
	d.Habits = append(d.Habits, h)
	return h, nil
}

// UpdateHabit replaces the habit with h's ID by h, keeping the day it was
// created. Its check-ins stay, and count toward the new target.
func (d *Data) UpdateHabit(h Habit) error {
	i := d.habitIndex(h.ID)
	if i < 0 {
		return ErrNoHabit
	}
	h.Name = strings.TrimSpace(h.Name)
	if err := h.validate(); err != nil {
		return err
	}
	h.Created = d.Habits[i].Created
	d.Habits[i] = h
	return nil
}

// DeleteHabit removes the habit with id and its check-ins. Focus sessions
// tied to it keep their time, no longer tied to a habit.
func (d *Data) DeleteHabit(id string) error {
	i := d.habitIndex(id)
	if i < 0 {
		return ErrNoHabit
	}
	d.Habits = slices.Delete(d.Habits, i, i+1)
	d.CheckIns = slices.DeleteFunc(d.CheckIns, func(c CheckIn) bool { return c.HabitID == id })
	for i := range d.Focus {
		if d.Focus[i].HabitID == id {
			d.Focus[i].HabitID = ""
		}
	}
	return nil
}
