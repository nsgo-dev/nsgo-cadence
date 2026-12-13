//go:build nsgoharmony

package screens

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/harmony"
)

// harmonyScreenshots saves each screen in the HarmonyOS look, in lang and
// the dark appearance or the light one, under the directory nsgo test
// -target saves screenshots to, to compare with HarmonyOS's own apps on
// the device it runs on.
func harmonyScreenshots(t *testing.T, lang string, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(harmony.Look{}), nsgotest.Locale(lang), nsgotest.WallTime(t0),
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
	app.Screenshot(name("editor"))
}

func TestHarmonyScreenshotsEnglishLight(t *testing.T) { harmonyScreenshots(t, "en", false) }
func TestHarmonyScreenshotsEnglishDark(t *testing.T)  { harmonyScreenshots(t, "en", true) }
func TestHarmonyScreenshotsChineseLight(t *testing.T) { harmonyScreenshots(t, "zh-Hans", false) }
func TestHarmonyScreenshotsChineseDark(t *testing.T)  { harmonyScreenshots(t, "zh-Hans", true) }
