//go:build js && wasm

package screens

import (
	"fmt"
	"testing"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/web"
)

// screenshots saves each screen in lang, the dark appearance or the light
// one, on a desktop's window or a phone's, under
// .nsgo/test/screenshots/web, to compare with shadcn/ui.
func screenshots(t *testing.T, lang string, dark, phone bool) {
	size, w, h := "desktop", core.Points(1280), core.Points(800)
	if phone {
		size, w, h = "phone", 390, 844
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	app := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale(lang), nsgotest.WallTime(t0), nsgotest.Size(w, h),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, lang)))
	name := func(screen string) string { return fmt.Sprintf("%s-%s-%s/%s", lang, appearance, size, screen) }
	for _, id := range []string{"today", "focus", "statistics", "settings"} {
		app.Press("id:tab-" + id)
		app.Screenshot(name(id))
	}
	app.Press("id:tab-statistics")
	app.ScrollIntoView("id:focus-time")
	app.Screenshot(name("statistics-end"))
	app.Press("id:tab-today")
	app.Press("id:habit-read-edit")
	app.Screenshot(name("editor"))
}

func TestScreenshotsEnglishLightDesktop(t *testing.T) { screenshots(t, "en", false, false) }
func TestScreenshotsEnglishLightPhone(t *testing.T)   { screenshots(t, "en", false, true) }
func TestScreenshotsEnglishDarkDesktop(t *testing.T)  { screenshots(t, "en", true, false) }
func TestScreenshotsEnglishDarkPhone(t *testing.T)    { screenshots(t, "en", true, true) }
func TestScreenshotsChineseLightDesktop(t *testing.T) { screenshots(t, "zh-Hans", false, false) }
func TestScreenshotsChineseLightPhone(t *testing.T)   { screenshots(t, "zh-Hans", false, true) }
func TestScreenshotsChineseDarkDesktop(t *testing.T)  { screenshots(t, "zh-Hans", true, false) }
func TestScreenshotsChineseDarkPhone(t *testing.T)    { screenshots(t, "zh-Hans", true, true) }
