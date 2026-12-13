package services

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
)

// focusing is a model with a session of 25 minutes started at now, paused
// after focused when paused.
func focusing(focused time.Duration, paused bool) model.Data {
	f := model.FocusSession{ID: "f", Start: now, Length: 25 * time.Minute, Resumed: now}
	if paused {
		f.Elapsed, f.Resumed = focused, time.Time{}
	}
	return model.Data{Focus: []model.FocusSession{f}}
}

// alpha is how opaque ic is at the point x, y of its 18-point square.
func alpha(t *testing.T, ic trayIcon, x, y float64) uint8 {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(ic.png()))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != iconPixels || b.Dy() != iconPixels {
		t.Fatalf("the icon is %v, want %d pixels square", b, iconPixels)
	}
	return color.NRGBAModel.Convert(img.At(int(x*iconPixels/18), int(y*iconPixels/18))).(color.NRGBA).A
}

func TestTrayIcon(t *testing.T) {
	running := focusing(0, false)
	half := now.Add(running.Focus[0].Length / 2)
	for _, c := range []struct {
		name string
		g    glyph
		// opaque and clear are points of the 18-point square the icon
		// covers and leaves clear.
		opaque, clear [][2]float64
	}{
		{"at rest", glyphOf(model.Data{}, now), [][2]float64{{9, 1.5}, {9, 6}, {9, 9}}, [][2]float64{{6, 9}, {0.5, 0.5}}},
		{"paused", glyphOf(focusing(5*time.Minute, true), now), [][2]float64{{9, 16.5}, {6.75, 9}, {11.25, 9}}, [][2]float64{{9, 9}}},
		{"just started", glyphOf(running, now), [][2]float64{{1.5, 9}, {9, 9}, {7, 7}, {11, 11}}, [][2]float64{{9, 3.25}}},
		// Half the time left fills the right half of the disc.
		{"half way", glyphOf(running, half), [][2]float64{{12, 9}, {9, 6}, {9, 12}}, [][2]float64{{6, 9}}},
		// The last second still shows a sliver at the top.
		{"last second", glyphOf(running, now.Add(running.Focus[0].Length-time.Second)), [][2]float64{{9.2, 5}}, [][2]float64{{12, 9}, {6, 9}}},
	} {
		ic := trayIcon{glyph: c.g, template: true}
		for _, p := range c.opaque {
			if a := alpha(t, ic, p[0], p[1]); a < 0xc0 {
				t.Errorf("%s, the icon is %d opaque at %v, want covered", c.name, a, p)
			}
		}
		for _, p := range c.clear {
			if a := alpha(t, ic, p[0], p[1]); a > 0x40 {
				t.Errorf("%s, the icon is %d opaque at %v, want clear", c.name, a, p)
			}
		}
	}
	if g := glyphOf(running, now.Add(time.Second)); g.steps != iconSteps {
		t.Errorf("a second in, the wedge is %d of %d steps, want them all", g.steps, iconSteps)
	}

	light := trayIcon{glyph: glyphOf(model.Data{}, now), light: true}
	img, _ := png.Decode(bytes.NewReader(light.png()))
	if c := color.NRGBAModel.Convert(img.At(iconPixels/2, iconPixels/2)).(color.NRGBA); c.R != 0xff || c.G != 0xff || c.B != 0xff {
		t.Errorf("a light icon is drawn in %v, want white", c)
	}
}

func TestTrayText(t *testing.T) {
	msgs := locales.In("en")
	d := focusing(0, false)
	d.Habits = []model.Habit{{ID: "read", Name: "Read"}}
	for _, c := range []struct {
		name           string
		d              model.Data
		at             time.Time
		title, tooltip string
	}{
		{"at rest", model.Data{}, now, "", "Cadence"},
		{"running", focusing(0, false), now.Add(90*time.Second + time.Millisecond), "23:30", "Focus · 23:30 left"},
		{"paused", focusing(5*time.Minute, true), now.Add(time.Hour), "20:00", "Focus · Paused"},
		{"tied to a habit", func() model.Data { d.Focus[0].HabitID = "read"; return d }(), now, "25:00", "Read · 25:00 left"},
	} {
		if title, tooltip := trayText(msgs, c.d, c.at); title != c.title || tooltip != c.tooltip {
			t.Errorf("%s, the tray shows %q and %q, want %q and %q", c.name, title, tooltip, c.title, c.tooltip)
		}
	}
}
