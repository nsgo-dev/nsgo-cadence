// Package store keeps the model and the settings in the app's NSGo
// storage on the device, as versioned JSON, and migrates older versions.
// It is their only writer: screens read them through its signals and
// change them through its methods.
package store

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"

	"github.com/oneo-dev/test-project-07/model"
)

// key is the storage entry that holds all of the model.
const key = "cadence"

// migration turns the JSON of one version of the model into the next.
type migration func(json.RawMessage) (json.RawMessage, error)

// migrations[i] upgrades version i+1 to i+2. Append one whenever the form
// of model.Data changes in a way older JSON does not decode into.
var migrations []migration

// Store holds the model for one app.
type Store struct {
	cx       *core.Scope
	data     *core.Persisted[model.Data]
	settings *core.Persisted[Settings]
	today    *core.Signal[model.Date]
}

var storeKey = core.NewKey[*Store]("cadence store", nil)

// Provide makes s the store Use returns under cx.
func Provide(cx *core.Scope, s *Store) { storeKey.Provide(cx, s) }

// Use returns the store Provide gave cx or an owner above it.
func Use(cx *core.Scope) *Store { return storeKey.Use(cx) }

// New returns the store kept in cx's storage, for the life of cx. It
// shows the app in the language the settings chose, finishes a focus
// session that ran out while the app was closed, and finishes a running
// one when it runs out.
func New(cx *core.Scope) *Store { return newStore(cx, migrations) }

func newStore(cx *core.Scope, steps []migration) *Store {
	s := &Store{cx: cx}
	s.data = core.NewPersisted(cx, key, model.Data{}, core.PersistOptions{
		Version: len(steps) + 1,
		Migrate: func(version int, data json.RawMessage) (json.RawMessage, error) {
			if version < 1 {
				return nil, fmt.Errorf("store: no version %d", version)
			}
			for _, step := range steps[version-1:] {
				var err error
				if data, err = step(data); err != nil {
					return nil, err
				}
			}
			return data, nil
		},
	})
	s.settings = newSettings(cx)
	if lang := s.settings.GetUntracked().Language; lang != "" {
		cx.SetLocale(lang)
	}
	s.today = core.NewSignal(cx, model.DateOf(cx.WallTime()))
	s.followDays()
	s.settle()
	cx.Effect(func() {
		if f, ok := s.data.Get().ActiveFocus(); ok {
			if due, ok := f.Due(); ok {
				cx.AfterFunc(max(due.Sub(cx.WallTime()), 0), s.settle)
			}
		}
	})
	return s
}

// followDays moves Today on at each midnight.
func (s *Store) followDays() {
	now := s.cx.WallTime()
	y, m, d := now.Date()
	midnight := time.Date(y, m, d+1, 0, 0, 0, 0, now.Location())
	s.cx.AfterFunc(midnight.Sub(now), func() {
		s.today.Set(model.DateOf(s.cx.WallTime()))
		s.followDays()
	})
}

func (s *Store) settle() {
	if f, ok := s.data.GetUntracked().ActiveFocus(); ok {
		if due, ok := f.Due(); ok && !s.cx.WallTime().Before(due) {
			s.update(func(d *model.Data) error {
				d.Settle(s.cx.WallTime())
				return nil
			})
		}
	}
}

// Data returns the model.
func (s *Store) Data() model.Data { return s.data.Get() }

// Err returns why the model reads as empty although the storage holds
// one: it does not decode, its version is newer than this app's or its
// migration failed. While it is set, every change fails with it, so the
// stored model is not overwritten.
func (s *Store) Err() error { return s.data.Err() }

// Today returns the day it is on the user's clock.
func (s *Store) Today() model.Date { return s.today.Get() }

// WeekStart returns the day the user's weeks start on.
func (s *Store) WeekStart() time.Weekday {
	return time.Weekday(i18n.Regional(s.cx).FirstDayOfWeek % 7)
}

// Due returns the habits due today.
func (s *Store) Due() []model.Due { return s.Data().Today(s.Today(), s.WeekStart()) }

// Streak returns the current and longest streaks of the habit with id.
func (s *Store) Streak(id string) model.Streak {
	return s.Data().Streak(id, s.Today(), s.WeekStart())
}

// Completion returns how many periods of the habit with id met its target
// from from through today.
func (s *Store) Completion(id string, from model.Date) model.Rate {
	return s.Data().Completion(id, from, s.Today(), s.WeekStart())
}

// update applies change to a copy of the model and keeps the result.
func (s *Store) update(change func(*model.Data) error) error {
	if err := s.data.Err(); err != nil {
		return err
	}
	d := s.data.GetUntracked().Clone()
	if err := change(&d); err != nil {
		return err
	}
	return s.data.Set(d)
}

// AddHabit adds h and returns it with its ID.
func (s *Store) AddHabit(h model.Habit) (model.Habit, error) {
	err := s.update(func(d *model.Data) (err error) {
		h, err = d.AddHabit(h, model.DateOf(s.cx.WallTime()))
		return err
	})
	return h, err
}

// UpdateHabit replaces the habit with h's ID by h.
func (s *Store) UpdateHabit(h model.Habit) error {
	return s.update(func(d *model.Data) error { return d.UpdateHabit(h) })
}

// DeleteHabit removes the habit with id and its check-ins.
func (s *Store) DeleteHabit(id string) error {
	return s.update(func(d *model.Data) error { return d.DeleteHabit(id) })
}

// CheckIn checks the habit with id in now.
func (s *Store) CheckIn(id string) error {
	return s.update(func(d *model.Data) error { return d.CheckIn(id, s.cx.WallTime()) })
}

// UndoCheckIn removes the habit's latest check-in today.
func (s *Store) UndoCheckIn(id string) error {
	return s.update(func(d *model.Data) error { return d.UndoCheckIn(id, model.DateOf(s.cx.WallTime())) })
}

// StartFocus starts a focus session of length, tied to the habit with
// habitID, or to none when it is "".
func (s *Store) StartFocus(habitID string, length time.Duration) error {
	return s.update(func(d *model.Data) error {
		_, err := d.StartFocus(habitID, length, s.cx.WallTime())
		return err
	})
}

// PauseFocus pauses the running focus session.
func (s *Store) PauseFocus() error {
	return s.update(func(d *model.Data) error { return d.PauseFocus(s.cx.WallTime()) })
}

// ResumeFocus resumes the paused focus session.
func (s *Store) ResumeFocus() error {
	return s.update(func(d *model.Data) error { return d.ResumeFocus(s.cx.WallTime()) })
}

// FinishFocus ends the focus session and checks in its habit.
func (s *Store) FinishFocus() error {
	return s.update(func(d *model.Data) error { return d.FinishFocus(s.cx.WallTime()) })
}
