package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/selected"
	"github.com/oneo-dev/test-project-07/screens"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// TestShellShowsEachSection selects each top-level section and finds its
// page.
func TestShellShowsEachSection(t *testing.T) {
	app := nsgotest.Start(t, screens.Root(selected.Look), nsgotest.Locale("en"))
	for i, s := range []struct{ id, title string }{
		{"today", "Today"}, {"focus", "Focus"}, {"statistics", "Statistics"}, {"settings", "Settings"},
	} {
		// A look with the system's tab bar has its tabs drawn by the system.
		if app.Exists("id:tab-" + s.id) {
			app.Press("id:tab-" + s.id)
		} else {
			app.SelectTab("id:tab-bar", i)
		}
		if got := app.Find("id:" + s.id + " >> role:header").Text; got != s.title {
			t.Errorf("the %s section is titled %q, want %q", s.id, got, s.title)
		}
	}
}

// TestFollowsSystemLanguage starts the app in Simplified Chinese.
func TestFollowsSystemLanguage(t *testing.T) {
	app := nsgotest.Start(t, screens.Root(selected.Look), nsgotest.Locale("zh-Hans-CN"))
	if got := app.Find("id:today >> role:header").Text; got != "今天" {
		t.Errorf("Today is titled %q in Simplified Chinese, want 今天", got)
	}
}
