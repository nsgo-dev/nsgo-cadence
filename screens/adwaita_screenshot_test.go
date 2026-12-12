//go:build linux && !android

package screens

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/adwaita"
)

// adwaitaScreenshots saves each screen in the Adwaita look, in lang and
// the dark appearance or the light one, under the directory nsgo test
// -target saves screenshots to, to compare with GNOME's own apps on the
// desktop it runs on.
func adwaitaScreenshots(t *testing.T, lang string, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(adwaita.Look{}), nsgotest.Locale(lang), nsgotest.WallTime(t0), nsgotest.Size(880, 680),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, lang)))
	name := func(screen string) string { return lang + "-" + appearance + "/" + screen }
	for _, id := range sections {
		show(app, id)
		app.Screenshot(name(id))
	}
	show(app, "statistics")
	app.ScrollIntoView("id:focus-time")
	app.Screenshot(name("statistics-end"))
	show(app, "focus")
	app.Press("id:focus-habit")
	app.Advance(time.Second)
	app.Screenshot(name("focus-habit"))
	app.Press("id:focus-habit-none")
	show(app, "today")
	app.Press("id:habit-meditate")
	app.Screenshot(name("today-checked"))
	app.Press("id:habit-read-edit")
	app.Find("id:habit-save")
	// The dialog comes in on the test's clock.
	app.Advance(time.Second)
	app.Screenshot(name("editor"))
	app.ScrollIntoView("id:habit-delete")
	app.Press("id:habit-delete")
	app.Advance(time.Second)
	app.Screenshot(name("delete"))
}

// adwaitaFormScreenshots saves Today and Focus on a window wide enough
// for the split view and on one narrow enough for the bar along the
// bottom.
func adwaitaFormScreenshots(t *testing.T, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(adwaita.Look{}), nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.Size(1280, 800),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, "en")))
	app.Screenshot("en-" + appearance + "/split-today")
	show(app, "focus")
	app.Screenshot("en-" + appearance + "/split-focus")
	app.Resize(400, 760)
	app.Settle()
	app.Screenshot("en-" + appearance + "/narrow-focus")
	show(app, "today")
	app.Screenshot("en-" + appearance + "/narrow-today")
}

func TestAdwaitaScreenshotsEnglishLight(t *testing.T) { adwaitaScreenshots(t, "en", false) }
func TestAdwaitaScreenshotsEnglishDark(t *testing.T)  { adwaitaScreenshots(t, "en", true) }
func TestAdwaitaScreenshotsChineseLight(t *testing.T) { adwaitaScreenshots(t, "zh-Hans", false) }
func TestAdwaitaScreenshotsChineseDark(t *testing.T)  { adwaitaScreenshots(t, "zh-Hans", true) }
func TestAdwaitaFormsLight(t *testing.T)              { adwaitaFormScreenshots(t, false) }
func TestAdwaitaFormsDark(t *testing.T)               { adwaitaFormScreenshots(t, true) }
