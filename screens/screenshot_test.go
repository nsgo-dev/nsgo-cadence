//go:build js && wasm

package screens

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-dev/test-project-07/look/web"
	"github.com/oneo-dev/test-project-07/model"
)

// seed is months of a user's habits, check-ins and focus sessions up to
// t0, as storage holds them, with the habits named in lang.
func seed(t *testing.T, lang string) map[string]string {
	names := []string{"Read", "Drink water", "Run", "Meditate"}
	if lang != "en" {
		names = []string{"阅读", "喝水", "跑步", "冥想"}
	}
	today := model.DateOf(t0)
	start := today.AddDays(-140)
	d := model.Data{Habits: []model.Habit{
		{ID: "read", Name: names[0], Icon: "book", Color: "blue", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 21}, Created: start},
		{ID: "water", Name: names[1], Icon: "water", Color: "teal", Period: model.Daily, Target: 3, Created: start},
		{ID: "run", Name: names[2], Icon: "run", Color: "orange", Period: model.Weekly, Target: 3, Created: start},
		{ID: "meditate", Name: names[3], Icon: "leaf", Color: "green", Period: model.Daily, Target: 1, Created: start},
	}}
	at := func(day model.Date, hour int) time.Time {
		return time.Date(day.Year, day.Month, day.Day, hour, 0, 0, 0, time.UTC)
	}
	for i := 0; i < 140; i++ {
		day := start.AddDays(i)
		if i%7 != 3 && i%11 != 5 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "read", Day: day, At: at(day, 21)})
		}
		for n := range 1 + (i*7)%3 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "water", Day: day, At: at(day, 9+n)})
		}
		if i%7 == 1 || i%7 == 3 || (i%7 == 5 && i%3 != 0) {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "run", Day: day, At: at(day, 7)})
		}
		if i > 90 && i%5 != 0 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "meditate", Day: day, At: at(day, 7)})
		}
	}
	d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "water", Day: today, At: at(today, 7)})
	for i, minutes := range []int{50, 25, 75, 0, 100, 25} {
		day := today.AddDays(i - 6)
		if minutes > 0 {
			length := time.Duration(minutes) * time.Minute
			d.Focus = append(d.Focus, model.FocusSession{ID: fmt.Sprint(i), HabitID: "read", Start: at(day, 14), Length: length, Elapsed: length, Ended: at(day, 14).Add(length)})
		}
	}
	data, err := json.Marshal(map[string]any{"version": 1, "value": d})
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"cadence": string(data)}
}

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
