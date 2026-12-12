// Package services reaches the platform's notifications, widgets, Live
// Activities, haptics, tray and global shortcuts. Each is a no-op where
// the platform lacks it, so screens never branch on the platform.
package services

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/store"
)

// Start runs the services for the life of cx, following s: the widget
// of today's progress, the Live Activity of the focus session under way
// and the haptics of check-ins and the timer.
func Start(cx *core.Scope, s *store.Store) {
	startWidget(cx, s)
	startActivity(cx, s)
	startHaptics(cx, s)
}
