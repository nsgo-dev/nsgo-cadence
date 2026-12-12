package store

import "github.com/nsgo-dev/nsgo/core"

// settingsKey is the storage entry that holds the settings, apart from
// the model so neither versions the other.
const settingsKey = "cadence-settings"

// Settings are the user's choices about the app itself.
type Settings struct {
	// RemindersOff silences every habit's reminder; its zero value keeps
	// them on.
	RemindersOff bool `json:"remindersOff,omitempty"`
	// Language is the BCP 47 tag of the language the app shows, "" for
	// the system's.
	Language string `json:"language,omitempty"`
}

func newSettings(cx *core.Scope) *core.Persisted[Settings] {
	return core.NewPersisted(cx, settingsKey, Settings{}, core.PersistOptions{Version: 1})
}

// Settings returns the user's settings.
func (s *Store) Settings() Settings { return s.settings.Get() }

// SetReminders turns every habit's reminders on or off.
func (s *Store) SetReminders(on bool) error {
	v := s.settings.GetUntracked()
	v.RemindersOff = !on
	return s.settings.Set(v)
}

// SetLanguage shows the app in the language tagged lang, or in the
// system's for "", from now on and on later launches.
func (s *Store) SetLanguage(lang string) error {
	v := s.settings.GetUntracked()
	v.Language = lang
	if err := s.settings.Set(v); err != nil {
		return err
	}
	s.cx.SetLocale(lang)
	return nil
}
