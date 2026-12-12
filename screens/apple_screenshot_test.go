//go:build darwin || ios

package screens

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/apple"
)

// appleApp starts the app in the Apple look on stored, in lang and the
// dark appearance or the light one, and names each screenshot of it under
// the directory nsgo test -target saves screenshots to, to compare with
// Apple's own apps on the iPhone, iPad, Mac or Apple Watch it runs on.
func appleApp(t *testing.T, lang string, dark bool, stored map[string]string) (*nsgotest.App, func(screen string) string) {
	if nsgotest.Target() == "" {
		t.Skip("screenshots need a target's pixels")
	}
	if onWatch() && !dark {
		t.Skip("a watch is always dark")
	}
	appearance := "light"
	if dark {
		appearance = "dark"
	}
	opts := []nsgotest.Option{nsgotest.Locale(lang), nsgotest.WallTime(t0),
		nsgotest.Environment(core.Environment{Dark: dark}), nsgotest.Storage(stored)}
	if strings.HasPrefix(nsgotest.Target(), "macos") {
		// A Mac's window as the user would open it, not a phone's.
		opts = append(opts, nsgotest.Size(1100, 720))
	}
	return nsgotest.Start(t, Root(apple.Look{}), opts...), func(screen string) string { return lang + "-" + appearance + "/" + screen }
}

// onWatch reports whether the tests run on an Apple Watch.
func onWatch() bool { return strings.HasPrefix(nsgotest.Target(), "watchos") }

// appleScreenshots saves each screen and the habit editor.
func appleScreenshots(t *testing.T, lang string, dark bool) {
	app, name := appleApp(t, lang, dark, seed(t, lang))
	for _, id := range sections {
		show(app, id)
		app.Screenshot(name(id))
	}
	// A watch's scroll gestures in tests overshoot, so it shows the end
	// of Statistics only to the user.
	if !onWatch() {
		show(app, "statistics")
		app.ScrollIntoView("id:focus-time")
		app.Screenshot(name("statistics-end"))
	}
	show(app, "today")
	app.Press("id:habit-read-edit")
	app.Find("id:habit-save")
	app.Screenshot(name("editor"))
}

// appleFocusScreenshot saves Focus with a session under way, started on
// the stored data so no control below a small screen's edge needs a
// press.
func appleFocusScreenshot(t *testing.T, lang string, dark bool) {
	app, name := appleApp(t, lang, dark, focusing(t, seed(t, lang)))
	show(app, "focus")
	app.Screenshot(name("focus-running"))
}

func TestAppleScreenshotsEnglishLight(t *testing.T) { appleScreenshots(t, "en", false) }
func TestAppleScreenshotsEnglishDark(t *testing.T)  { appleScreenshots(t, "en", true) }
func TestAppleScreenshotsChineseLight(t *testing.T) { appleScreenshots(t, "zh-Hans", false) }
func TestAppleScreenshotsChineseDark(t *testing.T)  { appleScreenshots(t, "zh-Hans", true) }

func TestAppleFocusScreenshotEnglishLight(t *testing.T) { appleFocusScreenshot(t, "en", false) }
func TestAppleFocusScreenshotEnglishDark(t *testing.T)  { appleFocusScreenshot(t, "en", true) }
func TestAppleFocusScreenshotChineseLight(t *testing.T) { appleFocusScreenshot(t, "zh-Hans", false) }
func TestAppleFocusScreenshotChineseDark(t *testing.T)  { appleFocusScreenshot(t, "zh-Hans", true) }
