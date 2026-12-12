//go:build windows

package screens

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/fluent"
)

// fluentScreenshots saves each screen in the Fluent look, in lang and the
// dark appearance or the light one, under the directory nsgo test
// -target saves screenshots to, to compare with Windows' own apps on the
// PC it runs on.
func fluentScreenshots(t *testing.T, lang string, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(fluent.Look{}), nsgotest.Locale(lang), nsgotest.WallTime(t0), nsgotest.Size(1120, 760),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, lang)))
	name := func(screen string) string { return lang + "-" + appearance + "/" + screen }
	for _, id := range sections {
		show(app, id)
		app.Screenshot(name(id))
	}
	show(app, "statistics")
	app.ScrollIntoView("id:focus-time")
	app.Screenshot(name("statistics-end"))
	show(app, "today")
	app.Press("id:habit-meditate")
	app.Screenshot(name("today-checked"))
	app.Press("id:habit-read-edit")
	app.Find("id:habit-save")
	// The dialog comes in on the test's clock.
	app.Advance(time.Second)
	app.Screenshot(name("editor"))
}

// fluentCompactScreenshots saves Today on a window too narrow for the
// open pane, with the pane compact and opened over the content.
func fluentCompactScreenshots(t *testing.T, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(fluent.Look{}), nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.Size(820, 640),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, "en")))
	app.Screenshot("en-" + appearance + "/compact")
	app.Press("id:pane-toggle")
	app.Advance(time.Second)
	app.Screenshot("en-" + appearance + "/compact-open")
}

func TestFluentScreenshotsEnglishLight(t *testing.T) { fluentScreenshots(t, "en", false) }
func TestFluentScreenshotsEnglishDark(t *testing.T)  { fluentScreenshots(t, "en", true) }
func TestFluentScreenshotsChineseLight(t *testing.T) { fluentScreenshots(t, "zh-Hans", false) }
func TestFluentScreenshotsChineseDark(t *testing.T)  { fluentScreenshots(t, "zh-Hans", true) }
func TestFluentCompactLight(t *testing.T)            { fluentCompactScreenshots(t, false) }
func TestFluentCompactDark(t *testing.T)             { fluentCompactScreenshots(t, true) }
