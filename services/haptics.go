package services

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/store"
)

// startHaptics plays a haptic as the user checks a habit in or undoes it,
// and as a focus session starts, pauses, resumes and ends, also by
// running out. cx.PlayHaptic plays them on iOS and Android alone.
func startHaptics(cx *core.Scope, s *store.Store) {
	var last moment
	first := true
	cx.Effect(func() {
		now := momentOf(s.Data())
		if !first {
			if h := hapticBetween(last, now); h != 0 {
				cx.PlayHaptic(h)
			}
		}
		last, first = now, false
	})
}

// moment is what of the model the haptics follow.
type moment struct {
	habits, checkIns int
	// focus is the ID of the session under way, "" for none.
	focus   string
	running bool
}

func momentOf(d model.Data) moment {
	m := moment{habits: len(d.Habits), checkIns: len(d.CheckIns)}
	if f, ok := d.ActiveFocus(); ok {
		m.focus, m.running = f.ID, f.Running()
	}
	return m
}

// hapticBetween is the haptic of the change from before to after, 0 for
// none: a success as a habit is checked in or a session ends, an impact
// as one starts, and a light one as a session pauses or resumes or a
// check-in is undone. Removing a habit, which takes its check-ins along,
// plays none.
func hapticBetween(before, after moment) core.Haptic {
	switch {
	case after.focus != before.focus && after.focus != "":
		return core.HapticMedium
	case after.focus != before.focus, after.checkIns > before.checkIns:
		return core.HapticSuccess
	case after.focus != "" && after.running != before.running:
		return core.HapticLight
	case after.checkIns < before.checkIns && after.habits == before.habits:
		return core.HapticLight
	}
	return 0
}
