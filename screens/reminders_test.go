package screens

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/model"
)

// skipOnTarget skips a test of the reminders a device's own notification
// center would take in the test's place.
func skipOnTarget(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target schedules the reminders in its own notification center")
	}
}

// scheduling is a device's environment where notifications can wait for
// a later time.
func scheduling(env core.Environment) core.Environment {
	env.ScheduledNotifications = true
	return env
}

// granted starts the app allowed to show notifications.
func granted(a *nsgotest.App) { a.NotificationPermission = core.NotificationsGranted }

// pending are the times of the reminders of the habit named title waiting
// to show.
func pending(app *nsgotest.App, title string) []time.Time {
	var at []time.Time
	for _, n := range app.PendingNotifications {
		if n.Title == title {
			at = append(at, n.At)
		}
	}
	slices.SortFunc(at, time.Time.Compare)
	return at
}

// showing reports whether a notification titled title shows.
func showing(app *nsgotest.App, title string) bool {
	return slices.ContainsFunc(app.Notifications, func(n core.Notification) bool { return n.Title == title })
}

// daysAt are n days' times hour o'clock from t0's day on.
func daysAt(from, n, hour int) []time.Time {
	var at []time.Time
	for i := range n {
		at = append(at, time.Date(t0.Year(), t0.Month(), t0.Day()+from+i, hour, 0, 0, 0, t0.Location()))
	}
	return at
}

func TestRemindersFollowHabits(t *testing.T) {
	skipOnTarget(t)
	eachLookIn(t, scheduling, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Run", false, 1)
		if app.NotificationPermission != core.NotificationsNotAsked {
			t.Fatalf("the app asked for notifications, %v, before a reminder was set", app.NotificationPermission)
		}

		show(app, "today")
		app.Press("id:new-habit")
		app.Type("id:habit-name", "Read")
		app.Press("id:habit-remind")
		if app.NotificationPermission != core.NotificationsGranted {
			t.Fatalf("setting a reminder left notifications %v, want them asked for and granted", app.NotificationPermission)
		}
		app.Press("id:habit-save")
		app.WaitForGone("id:habit-save", time.Second)
		if got, want := pending(app, "Read"), daysAt(0, 7, 9); !slices.Equal(got, want) {
			t.Fatalf("Read's reminders wait for %v, want %v", got, want)
		}
		if len(app.PendingNotifications) != 7 {
			t.Errorf("%d reminders wait, want only Read's 7", len(app.PendingNotifications))
		}

		app.Advance(time.Hour + time.Minute)
		if !showing(app, "Read") {
			t.Fatal("Read's reminder did not show at 9:00")
		}
		app.Press("role:checkbox Read")
		if showing(app, "Read") || !slices.Equal(pending(app, "Read"), daysAt(1, 6, 9)) {
			t.Errorf("after checking Read in, its reminder shows %v and the next wait for %v, want none and from tomorrow on", showing(app, "Read"), pending(app, "Read"))
		}
		app.Press("role:checkbox Read")
		if showing(app, "Read") || !slices.Equal(pending(app, "Read"), daysAt(1, 6, 9)) {
			t.Errorf("undoing the check-in after 9:00 shows the reminder %v and waits for %v, want it not shown again", showing(app, "Read"), pending(app, "Read"))
		}

		show(app, "settings")
		app.Press("id:reminders")
		if len(app.PendingNotifications) != 0 {
			t.Errorf("with reminders off, %d wait, want none", len(app.PendingNotifications))
		}
		app.Press("id:reminders")
		if !slices.Equal(pending(app, "Read"), daysAt(1, 6, 9)) {
			t.Errorf("with reminders back on, Read's wait for %v, want from tomorrow on", pending(app, "Read"))
		}

		show(app, "today")
		app.Press("label:Edit Read")
		app.Press("id:habit-remind")
		app.Press("id:habit-save")
		app.WaitForGone("id:habit-save", time.Second)
		if len(app.PendingNotifications) != 0 {
			t.Errorf("without its reminder, %d of Read's wait, want none", len(app.PendingNotifications))
		}
	})
}

// TestRemindersAtLaunch schedules the stored habits' reminders as the app
// starts where the user allowed them, and asks nothing where not yet. A
// permission given elsewhere, as for Android's Live Updates, schedules
// them from the next change on.
func TestRemindersAtLaunch(t *testing.T) {
	skipOnTarget(t)
	stored := seed(t, "en")
	eachLookIn(t, scheduling, func(t *testing.T, app *nsgotest.App) {
		if len(app.PendingNotifications) != 0 || app.NotificationPermission != core.NotificationsNotAsked {
			t.Errorf("before asking, the app scheduled %d reminders and left notifications %v", len(app.PendingNotifications), app.NotificationPermission)
		}
		app.NotificationPermission = core.NotificationsGranted
		show(app, "today")
		app.Press("role:checkbox Run")
		if len(pending(app, "Read")) == 0 {
			t.Error("Read's reminders were not scheduled once notifications were allowed elsewhere")
		}
	}, nsgotest.Storage(withReminder(t, stored)))
	eachLookIn(t, scheduling, func(t *testing.T, app *nsgotest.App) {
		if len(pending(app, "Read")) == 0 {
			t.Error("Read's reminders were not scheduled at launch")
		}
	}, nsgotest.Storage(withReminder(t, stored)), granted)
}

// withReminder is stored with a reminder at 9:00 on the habit Read.
func withReminder(t *testing.T, stored map[string]string) map[string]string {
	return changeStored(t, stored, func(d *model.Data) {
		for i := range d.Habits {
			if d.Habits[i].Name == "Read" {
				d.Habits[i].Reminder = &model.TimeOfDay{Hour: 9}
			}
		}
	})
}
