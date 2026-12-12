package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/widget"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// focusKind is the Live Activity of the focus session under way.
const focusKind = "focus"

// startActivity follows the focus session under way with a Live Activity
// on iOS and a Live Update on Android, and ends it as the session ends.
// It takes over the activity of an earlier run of the app, so a restart
// keeps one.
func startActivity(cx *core.Scope, s *store.Store) {
	var (
		current *widget.Activity
		shown   focusContent
		// dismissed is the session whose activity the user took away,
		// which comes back only with the next session, and asked the one
		// that asked for Android's notifications.
		dismissed, asked string
	)
	for _, a := range widget.Activities() {
		if a.Kind() != focusKind {
			continue
		}
		if current == nil {
			current = a
		} else {
			a.End(nil, widget.DismissNow)
		}
	}
	end := func() {
		if current != nil {
			current.End(nil, widget.DismissNow)
			current, shown = nil, focusContent{}
		}
	}
	cx.Effect(func() {
		d := s.Data()
		msgs := locales.For(cx)
		f, ok := d.ActiveFocus()
		if !ok || f.ID == dismissed {
			end()
			return
		}
		c := contentOf(msgs, d, f, cx.WallTime())
		if current != nil {
			if c == shown {
				return
			}
			err := current.Update(c.activity())
			if err == nil {
				shown = c
				return
			}
			current, shown = nil, focusContent{}
			if errors.Is(err, widget.ErrActivityEnded) {
				dismissed = f.ID
				return
			}
		}
		a, err := widget.StartActivity(focusKind, c.activity())
		if errors.Is(err, widget.ErrActivitiesDisabled) && cx.Env().OS() == core.OSAndroid && asked != f.ID {
			// Android shows Live Updates as notifications, which the user
			// is asked for as a session starts.
			asked = f.ID
			cx.RequestNotificationPermission(func(p core.NotificationPermission) {
				if p != core.NotificationsGranted || current != nil {
					return
				}
				if now, ok := s.Data().ActiveFocus(); ok && now.ID == f.ID {
					c := contentOf(locales.For(cx), s.Data(), now, cx.WallTime())
					if a, err := widget.StartActivity(focusKind, c.activity()); err == nil {
						current, shown = a, c
					}
				}
			})
			return
		}
		if err == nil {
			current, shown = a, c
		}
	})
}

// focusContent is what the activity of a session shows, which the
// system counts down by itself while the session runs.
type focusContent struct {
	title, body string
	// due is when a running session runs out; left is the time left in a
	// paused one.
	due  time.Time
	left time.Duration
}

// contentOf is what the activity shows of the session f at now.
func contentOf(msgs locales.Messages, d model.Data, f model.FocusSession, now time.Time) focusContent {
	c := focusContent{title: msgs.Focus()}
	if h, ok := d.Habit(f.HabitID); ok {
		c.title = h.Name
	}
	if due, ok := f.Due(); ok {
		c.due = due
	} else {
		c.left = f.Remaining(now)
		c.body = msgs.Paused()
	}
	return c
}

func (c focusContent) activity() widget.ActivityContent {
	a := widget.ActivityContent{Title: c.title, Body: c.body, Symbol: "timer"}
	if c.due.IsZero() {
		secs := int((c.left + time.Second - 1) / time.Second)
		a.Status = fmt.Sprintf("%02d:%02d", secs/60, secs%60)
		a.Symbol = "pause.circle"
	} else {
		a.Timer, a.Stale = c.due, c.due
	}
	return a
}
