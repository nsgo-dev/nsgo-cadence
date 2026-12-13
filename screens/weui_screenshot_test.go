//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package screens

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/weui"
)

// weuiScreenshots saves each screen in the WeUI look on a phone, in lang
// and the dark appearance or the light one, under .nsgo/test/screenshots/web.
// No target tests a mini program, and its render layer draws the web's
// CSS, so a browser's pixels stand in for WeChat DevTools' between the
// checks made there.
func weuiScreenshots(t *testing.T, lang string, dark bool) {
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	env := miniProgramEnv
	env.Dark = dark
	app := nsgotest.Start(t, Root(weui.Look{}), nsgotest.Locale(lang), nsgotest.WallTime(t0), nsgotest.Size(390, 844),
		nsgotest.Environment(env), nsgotest.Storage(seed(t, lang)))
	name := func(screen string) string { return "weui-" + lang + "-" + appearance + "/" + screen }
	for _, id := range sections {
		show(app, id)
		app.Screenshot(name(id))
	}
	show(app, "statistics")
	app.ScrollIntoView("id:focus-time")
	app.Screenshot(name("statistics-end"))
	show(app, "focus")
	app.Press("id:focus-habit")
	app.Find("id:focus-habit-read")
	app.Screenshot(name("focus-habit"))
	app.Press("id:focus-habit-read")
	show(app, "today")
	app.Press("id:habit-meditate")
	app.Screenshot(name("today-checked"))
	app.Press("id:habit-read-edit")
	app.Find("id:habit-save")
	app.Screenshot(name("editor"))
	app.ScrollIntoView("id:habit-delete")
	app.Screenshot(name("editor-end"))
}

func TestWeUIScreenshotsEnglishLight(t *testing.T) { weuiScreenshots(t, "en", false) }
func TestWeUIScreenshotsEnglishDark(t *testing.T)  { weuiScreenshots(t, "en", true) }
func TestWeUIScreenshotsChineseLight(t *testing.T) { weuiScreenshots(t, "zh-Hans", false) }
func TestWeUIScreenshotsChineseDark(t *testing.T)  { weuiScreenshots(t, "zh-Hans", true) }
