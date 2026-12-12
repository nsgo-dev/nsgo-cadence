package services

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestHapticBetween(t *testing.T) {
	idle := moment{habits: 2, checkIns: 5}
	running := moment{habits: 2, checkIns: 5, focus: "a", running: true}
	paused := moment{habits: 2, checkIns: 5, focus: "a"}
	for _, c := range []struct {
		name          string
		before, after moment
		want          core.Haptic
	}{
		{"check-in", idle, moment{habits: 2, checkIns: 6}, core.HapticSuccess},
		{"undo", idle, moment{habits: 2, checkIns: 4}, core.HapticLight},
		{"delete a habit", idle, moment{habits: 1, checkIns: 3}, 0},
		{"add a habit", idle, moment{habits: 3, checkIns: 5}, 0},
		{"start", idle, running, core.HapticMedium},
		{"pause", running, paused, core.HapticLight},
		{"resume", paused, running, core.HapticLight},
		{"finish", running, idle, core.HapticSuccess},
		{"finish and check in", running, moment{habits: 2, checkIns: 6}, core.HapticSuccess},
		{"check in while focusing", running, moment{habits: 2, checkIns: 6, focus: "a", running: true}, core.HapticSuccess},
		{"nothing", running, running, 0},
	} {
		if got := hapticBetween(c.before, c.after); got != c.want {
			t.Errorf("%s: plays %v, want %v", c.name, got, c.want)
		}
	}
}
