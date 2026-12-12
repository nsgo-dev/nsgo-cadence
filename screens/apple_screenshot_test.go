//go:build darwin || ios

package screens

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/apple"
)

// appleScreenshots saves each screen in the Apple look, in lang and the
// dark appearance or the light one, under the directory nsgo test
// -target saves screenshots to, to compare with Apple's own apps on the
// iPhone, iPad or Mac it runs on.
func appleScreenshots(t *testing.T, lang string, dark bool) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	opts := []nsgotest.Option{nsgotest.Locale(lang), nsgotest.WallTime(t0),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(seed(t, lang))}
	if strings.HasPrefix(nsgotest.Target(), "macos") {
		// A Mac's window as the user would open it, not a phone's.
		opts = append(opts, nsgotest.Size(1100, 720))
	}
	app := nsgotest.Start(t, Root(apple.Look{}), opts...)
	name := func(screen string) string { return lang + "-" + appearance + "/" + screen }
	for _, id := range sections {
		show(app, id)
		app.Screenshot(name(id))
	}
	show(app, "statistics")
	app.ScrollIntoView("id:focus-time")
	app.Screenshot(name("statistics-end"))
	show(app, "today")
	app.Press("id:habit-read-edit")
	app.Find("id:habit-save")
	app.Screenshot(name("editor"))
}

func TestAppleScreenshotsEnglishLight(t *testing.T) { appleScreenshots(t, "en", false) }
func TestAppleScreenshotsEnglishDark(t *testing.T)  { appleScreenshots(t, "en", true) }
func TestAppleScreenshotsChineseLight(t *testing.T) { appleScreenshots(t, "zh-Hans", false) }
func TestAppleScreenshotsChineseDark(t *testing.T)  { appleScreenshots(t, "zh-Hans", true) }
