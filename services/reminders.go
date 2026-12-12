package services

import (
	"maps"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

const (
	// reminderPrefix starts the ID of every reminder, which ends in its
	// habit's ID and day.
	reminderPrefix = "reminder:"
	// reminderDays is how many days, today first, have their reminders
	// scheduled, so they come on days the app does not run.
	reminderDays = 7
	// reminderLimit keeps within the 64 pending notifications iOS keeps
	// for an app; the earliest reminders go first.
	reminderLimit = 64
)

// reminders schedules each habit's reminders as the system's
// notifications. A reminder is one notification for one habit on one
// day, so a check-in takes away that day's alone.
type reminders struct {
	cx *core.Scope
	// allowed is whether the user lets the app show notifications, and
	// checked whether the app asked the system yet in this run.
	allowed *core.Signal[bool]
	checked bool
	// shown are the reminders this run scheduled, by ID; nil until the
	// first schedule cleared those of earlier runs.
	shown map[string]core.Notification
}

var remindersKey = core.NewKey[*reminders]("cadence reminders", nil)

// AskForReminders asks the user to let the app show reminders, with the
// system's prompt the first time, as they set one; the app never asks
// at launch. Where the platform has no notifications it does nothing.
func AskForReminders(cx *core.Scope) {
	if r := remindersKey.Use(cx); r != nil {
		cx.RequestNotificationPermission(r.answered)
	}
}

// startReminders keeps the reminders of the days ahead scheduled as the
// habits, their check-ins, the day, the settings and the language
// change, and cancels them all while the settings turn reminders off.
func startReminders(cx *core.Scope, s *store.Store) {
	r := &reminders{cx: cx, allowed: core.NewSignal(cx, false)}
	remindersKey.Provide(cx, r)
	cx.Effect(func() {
		if s.Settings().RemindersOff {
			if r.shown != nil {
				cx.CloseNotifications()
				r.shown = map[string]core.Notification{}
			}
			return
		}
		now := cx.WallTime()
		want := plan(locales.For(cx), s.Data(), s.Today(), s.WeekStart(), now)
		if !r.allowed.Get() {
			// Checking asks nothing, but on macOS it already touches the
			// notification center, so only a user with reminders does.
			if len(want) > 0 && !r.checked {
				r.checked = true
				cx.NotificationPermission(r.answered)
			}
			return
		}
		r.schedule(want, now)
	})
}

// answered follows the permission p the system answered with.
func (r *reminders) answered(p core.NotificationPermission) {
	r.checked = true
	r.allowed.Set(p == core.NotificationsGranted)
}

// schedule makes want the reminders scheduled, the first time in place of
// any an earlier run left, as the habits may have changed since. One
// whose time has passed is not shown again, but stays in the system's
// list until its habit is checked in.
func (r *reminders) schedule(want []core.Notification, now time.Time) {
	if r.shown == nil {
		r.cx.CloseNotifications()
		r.shown = map[string]core.Notification{}
	}
	next := make(map[string]core.Notification, len(want))
	for _, n := range want {
		next[n.ID] = n
	}
	for _, id := range slices.Sorted(maps.Keys(r.shown)) {
		if _, ok := next[id]; !ok {
			r.cx.CloseNotification(id)
		}
	}
	for _, n := range want {
		old, ok := r.shown[n.ID]
		if !n.At.After(now) || ok && old.Title == n.Title && old.Body == n.Body && old.At.Equal(n.At) {
			continue
		}
		r.cx.ShowNotification(n, nil)
	}
	r.shown = next
}

// plan returns the reminders wanted at now, earliest first: one for each
// habit with a reminder on each of the days from today that it is due and
// not yet complete, at its reminder time on the clock of now's location.
// Today's past ones are kept, and at most reminderLimit to come.
func plan(msgs locales.Messages, d model.Data, today model.Date, weekStart time.Weekday, now time.Time) []core.Notification {
	var out []core.Notification
	ahead := 0
	for i := range reminderDays {
		day := today.AddDays(i)
		for _, u := range d.Today(day, weekStart) {
			r := u.Habit.Reminder
			if r == nil || u.Complete() {
				continue
			}
			at := time.Date(day.Year, day.Month, day.Day, r.Hour, r.Minute, 0, 0, now.Location())
			out = append(out, core.Notification{ID: reminderID(u.Habit.ID, day), Title: u.Habit.Name, Body: reminderBody(msgs, u), At: at})
		}
	}
	slices.SortStableFunc(out, func(a, b core.Notification) int { return a.At.Compare(b.At) })
	for i, n := range out {
		if n.At.After(now) {
			if ahead++; ahead > reminderLimit {
				return out[:i]
			}
		}
	}
	return out
}

func reminderID(habitID string, day model.Date) string {
	return reminderPrefix + habitID + ":" + day.String()
}

// reminderBody is what a reminder says under the habit's name: what the
// Today list says of it.
func reminderBody(msgs locales.Messages, u model.Due) string {
	switch {
	case u.Habit.Period == model.Weekly:
		return msgs.DoneThisWeek(u.Done, u.Habit.Target)
	case u.Habit.Target > 1:
		return msgs.DoneToday(u.Done, u.Habit.Target)
	}
	return ""
}
