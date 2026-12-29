package screens

import (
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-cadence/look"
	"github.com/nsgo-dev/nsgo-cadence/look/adwaita"
	"github.com/nsgo-dev/nsgo-cadence/look/apple"
	"github.com/nsgo-dev/nsgo-cadence/look/fluent"
	"github.com/nsgo-dev/nsgo-cadence/look/harmony"
	"github.com/nsgo-dev/nsgo-cadence/look/material"
	"github.com/nsgo-dev/nsgo-cadence/look/web"
	"github.com/nsgo-dev/nsgo-cadence/look/weui"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// t0 is 08:00 on a Tuesday.
var t0 = time.Date(2026, time.December, 8, 8, 0, 0, 0, time.UTC)

// looks are those the screens are tested in, each on the devices whose
// forms it has and on the targets, by name's prefix, that ship it: the
// web look; the Apple look on an iPhone, with the system's tab bar, on a
// Mac, with a sidebar, and on a watch, with a vertical page list; the
// Material look on an Android phone, with the system's navigation bar,
// and on a tablet, with a navigation rail; the Fluent look on Windows,
// with its navigation pane open; the Adwaita look on Linux, with its
// split view; the HarmonyOS look on a HarmonyOS phone, which reports
// itself as Android, with the system's tab bar; and the WeUI look in the
// WeChat mini program on a phone, which reports the phone's OS as
// simulated, with WeUI's tab bar.
var looks = []struct {
	name   string
	target string
	look   look.Look
	// env is the device's environment, nil for the defaults.
	env  *core.Environment
	opts []nsgotest.Option
}{
	{"web", "web", web.Look{}, nil, nil},
	{"iphone", "ios", apple.Look{}, &iPhoneEnv, nil},
	{"mac", "macos", apple.Look{}, &macEnv, []nsgotest.Option{nsgotest.Size(1280, 800)}},
	{"watch", "watchos", apple.Look{}, &watchEnv, []nsgotest.Option{nsgotest.Size(187, 223)}},
	{"android", "android", material.Look{}, &androidPhoneEnv, nil},
	{"android-tablet", "android", material.Look{}, &androidTabletEnv, []nsgotest.Option{nsgotest.Size(1280, 800)}},
	{"windows", "windows", fluent.Look{}, &windowsEnv, []nsgotest.Option{nsgotest.Size(1280, 800)}},
	{"linux", "linux", adwaita.Look{}, &linuxEnv, []nsgotest.Option{nsgotest.Size(1280, 800)}},
	{"harmonyos", "harmonyos", harmony.Look{}, &harmonyEnv, nil},
	{"miniprogram", "miniprogram_wechat", weui.Look{}, &miniProgramEnv, nil},
}

var (
	iPhoneEnv        = core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}
	macEnv           = core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}
	watchEnv         = core.Environment{OS: core.OSIOS, Idiom: core.IdiomWatch}
	androidPhoneEnv  = core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}
	androidTabletEnv = core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTablet}
	windowsEnv       = core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}
	linuxEnv         = core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}
	harmonyEnv       = core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}
	miniProgramEnv   = core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Simulated: true}

	iPhone        = nsgotest.Environment(iPhoneEnv)
	iPad          = nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet})
	mac           = nsgotest.Environment(macEnv)
	watch         = nsgotest.Environment(watchEnv)
	androidPhone  = nsgotest.Environment(androidPhoneEnv)
	androidTablet = nsgotest.Environment(androidTabletEnv)
	windows       = nsgotest.Environment(windowsEnv)
	linux         = nsgotest.Environment(linuxEnv)
	harmonyPhone  = nsgotest.Environment(harmonyEnv)
	miniProgram   = nsgotest.Environment(miniProgramEnv)
)

// deviceOpts start the app as l's device, in its environment as change
// changes it when change is not nil.
func deviceOpts(l int, change func(core.Environment) core.Environment) []nsgotest.Option {
	var opts []nsgotest.Option
	if e := looks[l].env; e != nil || change != nil {
		var env core.Environment
		if e != nil {
			env = *e
		}
		if change != nil {
			env = change(env)
		}
		opts = append(opts, nsgotest.Environment(env))
	}
	return append(opts, looks[l].opts...)
}

// eachLook runs test in each look, on the devices looks lists.
func eachLook(t *testing.T, test func(t *testing.T, app *nsgotest.App), opts ...nsgotest.Option) {
	eachLookIn(t, nil, test, opts...)
}

// eachLookIn runs test as eachLook does, in each device's environment as
// change changes it when change is not nil.
func eachLookIn(t *testing.T, change func(core.Environment) core.Environment, test func(t *testing.T, app *nsgotest.App), opts ...nsgotest.Option) {
	for i, l := range looks {
		// A target is the device it runs on, so it tests only its own.
		if target := nsgotest.Target(); target != "" && !strings.HasPrefix(target, l.target) {
			continue
		}
		t.Run(l.name, func(t *testing.T) {
			opts := append(append([]nsgotest.Option{nsgotest.Locale("en"), nsgotest.WallTime(t0), nsgotest.PendingAlerts()}, deviceOpts(i, change)...), opts...)
			test(t, nsgotest.Start(t, Root(l.look), opts...))
		})
	}
}

// sections are the shell's sections, in order.
var sections = []string{"today", "focus", "statistics", "settings"}

// show selects the section id: with its tab, or in the system's tab bar,
// whose tabs are the system's.
func show(app *nsgotest.App, id string) {
	if app.Exists("id:tab-" + id) {
		app.Press("id:tab-" + id)
		return
	}
	app.SelectTab("id:tab-bar", slices.Index(sections, id))
}

// addHabit adds a habit named name with the editor, choosing its symbol
// and color and repeating every week when weekly is set.
func addHabit(app *nsgotest.App, name string, weekly bool, target int) {
	show(app, "today")
	app.Press("id:new-habit")
	app.Type("id:habit-name", name)
	app.Press("id:habit-icon-book")
	app.Press("id:habit-color-teal")
	if weekly {
		app.Press("id:habit-period-week")
	}
	for range target - 1 {
		app.Press("id:habit-target-plus")
	}
	app.Press("id:habit-save")
	app.WaitForGone("id:habit-save", time.Second)
}

// checked reports whether the habit named name is checked off on Today.
func checked(app *nsgotest.App, name string) bool {
	return app.Find("role:checkbox " + name).Props.Checked
}

// on reports whether the switch selector names is on, the system's own
// switch included, which the platform draws.
func on(app *nsgotest.App, selector string) bool {
	v := app.FindMounted(selector)
	if checked, ok := v.NativeProps["checked"].(bool); ok {
		return checked
	}
	return v.Props.Checked
}

// confirm answers the question the delete button asks, as each look asks
// it.
func confirm(app *nsgotest.App, button string) {
	if app.Exists("id:" + button + "-confirmed") {
		app.Press("id:" + button + "-confirmed")
		return
	}
	app.Answer(1)
}

// choose picks the option id of the select with testID, opening it first
// where the look shows its options on demand.
func choose(app *nsgotest.App, testID, id string) {
	if !app.Exists("id:" + testID + "-" + id) {
		app.Press("id:" + testID)
	}
	app.Press("id:" + testID + "-" + id)
}

func TestTodayStartsEmpty(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		app.Find("id:no-habits")
		show(app, "statistics")
		app.Find("id:no-statistics")
	})
}

func TestCheckInAndUndo(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		if checked(app, "Read") {
			t.Fatal("a new habit is checked off")
		}
		app.Press("role:checkbox Read")
		if !checked(app, "Read") {
			t.Fatal("pressing the habit did not check it in")
		}
		app.Press("role:checkbox Read")
		if checked(app, "Read") {
			t.Fatal("pressing a checked habit did not undo its check-in")
		}
	})
}

func TestTargetsCountCheckIns(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Water", false, 3)
		addHabit(app, "Run", true, 2)
		app.Find("text:0/3 today")
		app.Find("text:0/2 this week")
		app.Press("role:checkbox Water")
		app.Press("role:checkbox Water")
		app.Find("text:2/3 today")
		app.Press("role:checkbox Water")
		if !checked(app, "Water") {
			t.Fatal("three check-ins did not complete a target of three")
		}
		// A complete habit's press undoes today's latest check-in.
		app.Press("role:checkbox Water")
		app.Find("text:2/3 today")
	})
}

func TestEditAndDeleteHabit(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("label:Edit Read")
		if got := app.Find("id:habit-name").Text; got != "Read" {
			t.Fatalf("the editor opened on %q, want Read", got)
		}
		app.Clear("id:habit-name")
		if app.Enabled("id:habit-save") {
			t.Fatal("a habit without a name can be saved")
		}
		app.Type("id:habit-name", "Read a book")
		app.Press("id:habit-remind")
		app.Press("id:habit-save")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("role:checkbox Read a book")

		app.Press("label:Edit Read a book")
		app.Press("id:habit-delete")
		confirm(app, "habit-delete")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("id:no-habits")
	})
}

func TestCancelKeepsHabit(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("label:Edit Read")
		app.Clear("id:habit-name")
		app.Type("id:habit-name", "Write")
		app.Press("id:habit-cancel")
		app.WaitForGone("id:habit-save", time.Second)
		app.Find("role:checkbox Read")
	})
}

func TestFocusSession(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		id := firstHabitID(t, app)
		show(app, "focus")
		app.Press("id:focus-length-15")
		app.Find("text:15:00")
		choose(app, "focus-habit", id)
		app.Press("id:focus-start")
		app.Advance(time.Minute)
		app.Find("text:14:00")
		app.Press("id:focus-pause")
		app.Advance(time.Minute)
		app.Find("text:14:00")
		app.Find("text:Paused")
		app.Press("id:focus-resume")
		app.Advance(5 * time.Second)
		app.Find("text:13:55")
		app.Press("id:focus-finish")
		app.Find("id:focus-start")
		show(app, "today")
		if !checked(app, "Read") {
			t.Fatal("finishing a focus session tied to Read did not check it in")
		}
	})
}

func TestFocusRunsOut(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		show(app, "focus")
		app.Press("id:focus-start")
		app.Find("text:25:00")
		app.Advance(25 * time.Minute)
		app.Find("id:focus-start")
		show(app, "statistics")
		app.Find("id:focus-time >> text:25 min")
	})
}

// firstHabitID is the ID of the habit the Today list shows first.
func firstHabitID(t *testing.T, app *nsgotest.App) string {
	t.Helper()
	for _, v := range app.Query("role:checkbox") {
		return strings.TrimPrefix(v.Props.TestID, "habit-")
	}
	t.Fatal("no habit on Today")
	return ""
}

func TestStatistics(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		addHabit(app, "Read", false, 1)
		app.Press("role:checkbox Read")
		show(app, "statistics")
		app.Find("text:1 day · best 1 day")
		app.Find("id:heat-map")
		app.Find("id:completion >> text:100%")
		app.Find("id:focus-time")
		// A row of the streaks opens its habit in the editor.
		app.Press("id:statistics >> text:Read")
		if got := app.Find("id:habit-name").Text; got != "Read" {
			t.Fatalf("the editor opened on %q, want Read", got)
		}
	})
}

func TestSettings(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		show(app, "settings")
		system := app.Find("id:settings >> role:header").Text
		if !on(app, "id:reminders") {
			t.Fatal("reminders start off")
		}
		app.Press("id:reminders")
		if on(app, "id:reminders") {
			t.Fatal("reminders did not turn off")
		}
		app.Press("id:language-zh-Hans")
		if got := app.Find("id:settings >> role:header").Text; got != "设置" {
			t.Errorf("in Simplified Chinese, Settings is titled %q, want 设置", got)
		}
		app.Press("id:language-system")
		if got := app.Find("id:settings >> role:header").Text; got != system {
			t.Errorf("in the system's language again, Settings is titled %q, want %q", got, system)
		}
	})
}

// TestKeepsSettings starts the app again on what the first run stored,
// in a desktop's window: on the Linux target, the web look's bottom bar,
// which a phone's window shows, takes no presses.
func TestKeepsSettings(t *testing.T) {
	stored := map[string]string{}
	first := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Size(1280, 800))
	first.Press("id:tab-settings")
	first.Press("id:language-zh-Hans")
	first.Press("id:reminders")
	first.Settle()
	for _, k := range first.Storage().Keys() {
		v, _ := first.Storage().GetItem(k)
		stored[k] = v
	}
	again := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Size(1280, 800), nsgotest.Storage(stored))
	again.Find("id:tab-today >> text:今天")
	again.Press("id:tab-settings")
	if again.Find("id:reminders").Props.Checked {
		t.Fatal("reminders turned back on")
	}
}

// TestWebShell shows the sidebar on a wide window and the bottom bar on a
// narrow one.
func TestWebShell(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "web" {
		t.Skip("the window of a target other than the browser keeps its size")
	}
	app := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Size(1280, 800))
	app.Find("text:Cadence")
	for _, id := range []string{"today", "focus", "statistics", "settings"} {
		app.Press("id:tab-" + id)
		app.Find("id:" + id)
	}
	app.Resize(390, 844)
	if app.Exists("text:Cadence") {
		t.Error("a phone's window shows the sidebar")
	}
	show(app, "focus")
	app.Find("id:focus")
}

func TestWebFollowsAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app := nsgotest.Start(t, Root(web.Look{}), nsgotest.Locale("en"), nsgotest.Environment(core.Environment{Dark: dark}))
		if got := app.Find("id:today").Parent.Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the background is dark %v", dark, got)
		}
	}
}

// TestAppleShell shows the system's tab bar on an iPhone and a sidebar on
// a Mac and on a wide iPad window, and keeps the section and its state as
// an iPad's window changes form.
func TestAppleShell(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	phone := nsgotest.Start(t, Root(apple.Look{}), nsgotest.Locale("en"), iPhone)
	if bar := phone.FindMounted("id:tab-bar"); bar.Kind != nsgotest.KindNative {
		t.Fatal("an iPhone has no system tab bar")
	}
	if phone.Exists("id:tab-today") {
		t.Error("an iPhone shows the sidebar")
	}

	desktop := nsgotest.Start(t, Root(apple.Look{}), nsgotest.Locale("en"), mac, nsgotest.Size(1280, 800))
	desktop.Find("id:tab-statistics")

	tablet := nsgotest.Start(t, Root(apple.Look{}), nsgotest.Locale("en"), iPad, nsgotest.Size(1180, 820))
	tablet.Find("text:Cadence")
	tablet.Press("id:tab-focus")
	tablet.Press("id:focus-length-15")
	tablet.Resize(500, 820)
	if tablet.Exists("id:tab-focus") {
		t.Fatal("a narrow iPad window shows the sidebar")
	}
	tablet.Find("id:focus >> text:15:00")
	tablet.Resize(1180, 820)
	tablet.Find("id:tab-focus")
	tablet.Find("id:focus >> text:15:00")
}

// TestAppleFollowsAppearance draws the Apple look in the system's light
// or dark appearance.
func TestAppleFollowsAppearance(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	for _, env := range []core.Environment{{OS: core.OSIOS, Idiom: core.IdiomPhone}, {OS: core.OSMacOS, Idiom: core.IdiomDesktop}} {
		for _, dark := range []bool{false, true} {
			env.Dark = dark
			app := nsgotest.Start(t, Root(apple.Look{}), nsgotest.Locale("en"), nsgotest.Environment(env))
			if got := app.Find("id:today").Parent.Parent.Style.Background.Dark(); got != dark {
				t.Errorf("on %v with the dark appearance %v, the background is dark %v", env.OS, dark, got)
			}
		}
	}
}

// TestMaterialShell shows the system's navigation bar on an Android
// phone and a navigation rail on a wide window, and keeps the section and
// its state as the window changes form.
func TestMaterialShell(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	phone := nsgotest.Start(t, Root(material.Look{}), nsgotest.Locale("en"), androidPhone)
	if bar := phone.FindMounted("id:tab-bar"); bar.Kind != nsgotest.KindNative {
		t.Fatal("an Android phone has no system navigation bar")
	}
	if phone.Exists("id:tab-today") {
		t.Error("an Android phone shows the navigation rail")
	}

	tablet := nsgotest.Start(t, Root(material.Look{}), nsgotest.Locale("en"), androidTablet, nsgotest.Size(1280, 800))
	tablet.Press("id:tab-focus")
	tablet.Press("id:focus-length-15")
	tablet.Resize(500, 800)
	if tablet.Exists("id:tab-focus") {
		t.Fatal("a compact window shows the navigation rail")
	}
	tablet.FindMounted("id:tab-bar")
	tablet.Find("id:focus >> text:15:00")
	tablet.Resize(1280, 800)
	tablet.Find("id:tab-focus")
	tablet.Find("id:focus >> text:15:00")
}

// TestMaterialFollowsAppearance draws the Material look in the system's
// light or dark appearance.
func TestMaterialFollowsAppearance(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	for _, dark := range []bool{false, true} {
		app := nsgotest.Start(t, Root(material.Look{}), nsgotest.Locale("en"), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Dark: dark}))
		if got := app.Find("id:today").Parent.Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the background is dark %v", dark, got)
		}
	}
}

// TestWatchPages shows a watch's sections as a vertical page list, and
// keeps Focus on the screen as it shortens once a session starts, rather
// than show the page after it.
func TestWatchPages(t *testing.T) {
	if target := nsgotest.Target(); target != "" && !strings.HasPrefix(target, "watchos") {
		t.Skip("a target other than a watch is the device it runs on")
	}
	app := nsgotest.Start(t, Root(apple.Look{}), nsgotest.Locale("en"), nsgotest.WallTime(t0), watch, nsgotest.Size(187, 223))
	if app.Exists("text:Cadence") {
		t.Error("a watch shows the sidebar")
	}
	show(app, "focus")
	app.ScrollIntoView("id:focus-start")
	app.Press("id:focus-start")
	app.Find("id:focus-pause")
	focus := app.Find("id:focus")
	top, bottom := focus.Frame.Origin.Y, focus.Frame.Origin.Y+focus.Frame.Size.Height
	if y := focus.Parent.Offset.Y; y < top || y+223 > bottom+0.5 {
		t.Errorf("the list rests at %v, off Focus from %v to %v", y, top, bottom)
	}

	// The Digital Crown turns the part of a reminder's time last tapped.
	show(app, "today")
	app.Press("id:new-habit")
	app.Press("id:habit-remind")
	app.AccessibilityAction("id:habit-time-hour", core.ActionIncrement)
	app.AccessibilityAction("id:habit-time-minute", core.ActionDecrement)
	app.Find("id:habit-time-hour >> text:10")
	app.Find("id:habit-time-minute >> text:59")
}

// TestMaterialFollowsDynamicColors draws the Material look, its page and
// the system's navigation bar, in the device's dynamic colors, follows a
// new wallpaper's in place, and keeps Material 3's baseline ones on a
// device without them.
func TestMaterialFollowsDynamicColors(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a target is the device it runs on")
	}
	scheme := func(surface, indicator core.Color) *core.DynamicColors {
		return &core.DynamicColors{
			Light: core.ColorScheme{Surface: surface, SecondaryContainer: indicator},
			Dark:  core.ColorScheme{Surface: core.RGB(0x1a1110), SecondaryContainer: core.RGB(0x5d3f3b)},
		}
	}
	check := func(app *nsgotest.App, when string, surface, indicator core.Color) {
		t.Helper()
		if got := app.Find("id:today").Parent.Parent.Parent.Style.Background; got != surface {
			t.Errorf("%s, the page is %v, want %v", when, got, surface)
		}
		if got := app.FindMounted("id:tab-bar").NativeProps["indicator"]; got != float64(indicator) {
			t.Errorf("%s, the navigation bar's indicator is %v, want %v", when, got, float64(indicator))
		}
	}

	app := nsgotest.Start(t, Root(material.Look{}), nsgotest.Locale("en"), androidPhone)
	check(app, "without dynamic colors", core.RGB(0xfef7ff), core.RGB(0xe8def8))
	red := scheme(core.RGB(0xfff8f6), core.RGB(0xe7bdb6))
	app.SetDynamicColors(red)
	check(app, "with a red wallpaper", red.Light.Surface, red.Light.SecondaryContainer)
	green := scheme(core.RGB(0xf5fbf5), core.RGB(0xb4ccbd))
	app.SetDynamicColors(green)
	check(app, "after a new green wallpaper", green.Light.Surface, green.Light.SecondaryContainer)
	app.SetDynamicColors(nil)
	check(app, "once dynamic colors are gone", core.RGB(0xfef7ff), core.RGB(0xe8def8))
}

// TestFluentShell keeps the navigation pane open on a wide window, with
// each section's name, and compact on a narrower one, where its toggle
// opens it over the content until the user picks a section; the
// sections keep their state throughout.
func TestFluentShell(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "windows" {
		t.Skip("a target other than Windows is the device it runs on")
	}
	app := nsgotest.Start(t, Root(fluent.Look{}), nsgotest.Locale("en"), windows, nsgotest.Size(1280, 800))
	app.Find("text:Cadence")
	if w := app.Find("id:tab-focus").Frame.Size.Width; w < 200 {
		t.Fatalf("a wide window's pane is %v wide, want it open", w)
	}
	app.Press("id:tab-focus")
	app.Press("id:focus-length-15")

	app.Resize(800, 700)
	app.Settle()
	if w := app.Find("id:tab-focus").Frame.Size.Width; w > 48 {
		t.Fatalf("a narrower window's pane is %v wide, want it compact", w)
	}
	app.Find("id:focus >> text:15:00")
	app.Press("id:pane-toggle")
	app.Settle()
	if w := app.Find("id:tab-today").Frame.Size.Width; w < 200 {
		t.Fatalf("the toggle opened the pane %v wide", w)
	}
	app.Press("id:tab-today")
	app.Settle()
	if w := app.Find("id:tab-today").Frame.Size.Width; w > 48 {
		t.Errorf("picking a section left the pane %v wide over the content", w)
	}
	app.Press("id:tab-focus")
	app.Find("id:focus >> text:15:00")
}

// TestFluentFollowsAppearance draws the Fluent look in the system's light
// or dark appearance.
func TestFluentFollowsAppearance(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "windows" {
		t.Skip("a target other than Windows is the device it runs on")
	}
	for _, dark := range []bool{false, true} {
		app := nsgotest.Start(t, Root(fluent.Look{}), nsgotest.Locale("en"), nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Dark: dark}))
		if got := app.Find("id:today").Parent.Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the window is dark %v", dark, got)
		}
	}
}

// TestAdwaitaShell shows the view switcher in the header bar, moves it to
// a bar along the bottom of a narrow window and a split view's sidebar on
// a wide one, and keeps the sections' state throughout.
func TestAdwaitaShell(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "linux" {
		t.Skip("a target other than Linux is the device it runs on")
	}
	app := nsgotest.Start(t, Root(adwaita.Look{}), nsgotest.Locale("en"), linux, nsgotest.Size(880, 680))
	if app.Exists("text:Cadence") {
		t.Error("a window narrower than the split view shows the sidebar")
	}
	if y := origin(app.Find("id:tab-focus")).Y; y > 47 {
		t.Fatalf("the view switcher is at %v, want it in the header bar", y)
	}
	app.Press("id:tab-focus")
	app.Press("id:focus-length-15")

	app.Resize(400, 700)
	app.Settle()
	if y := origin(app.Find("id:tab-focus")).Y; y < 600 {
		t.Fatalf("a narrow window's view switcher is at %v, want it along the bottom", y)
	}
	app.Press("id:tab-today")
	app.Find("id:new-habit")
	app.Press("id:tab-focus")
	app.Find("id:focus >> text:15:00")

	app.Resize(1280, 800)
	app.Settle()
	app.Find("text:Cadence")
	if x := origin(app.Find("id:tab-today")).X; x > 280 {
		t.Fatalf("a wide window's sidebar is at %v, want it on the left", x)
	}
	app.Find("id:focus >> text:15:00")
	app.Press("id:tab-today")
	app.Press("id:tab-focus")
	app.Find("id:focus >> text:15:00")
}

// origin is where v is in the window.
func origin(v *nsgotest.View) core.Point {
	var p core.Point
	for ; v != nil; v = v.Parent {
		p.X += v.Frame.Origin.X
		p.Y += v.Frame.Origin.Y
	}
	return p
}

// TestAdwaitaFollowsAppearance draws the Adwaita look in the system's
// light or dark appearance.
func TestAdwaitaFollowsAppearance(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "linux" {
		t.Skip("a target other than Linux is the device it runs on")
	}
	for _, dark := range []bool{false, true} {
		app := nsgotest.Start(t, Root(adwaita.Look{}), nsgotest.Locale("en"), nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Dark: dark}))
		if got := app.Find("id:today").Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the window is dark %v", dark, got)
		}
	}
}

// TestHarmonyShell shows the system's tab bar along the bottom and keeps
// each section's state as the user moves between them.
func TestHarmonyShell(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "harmonyos" {
		t.Skip("a target other than HarmonyOS is the device it runs on")
	}
	app := nsgotest.Start(t, Root(harmony.Look{}), nsgotest.Locale("en"), harmonyPhone)
	bar := app.FindMounted("id:tab-bar")
	if bar.Kind != nsgotest.KindNative {
		t.Fatal("a HarmonyOS phone has no system tab bar")
	}
	if y := origin(bar).Y; y < 600 {
		t.Fatalf("the tab bar is at %v, want it along the bottom", y)
	}
	show(app, "focus")
	app.Press("id:focus-length-15")
	show(app, "today")
	app.Find("id:new-habit")
	show(app, "focus")
	app.Find("id:focus >> text:15:00")
}

// TestHarmonyFollowsAppearance draws the HarmonyOS look, its page and the
// system's tab bar, in the system's light or dark appearance.
func TestHarmonyFollowsAppearance(t *testing.T) {
	if target := nsgotest.Target(); target != "" && target != "harmonyos" {
		t.Skip("a target other than HarmonyOS is the device it runs on")
	}
	for _, dark := range []bool{false, true} {
		env := harmonyEnv
		env.Dark = dark
		app := nsgotest.Start(t, Root(harmony.Look{}), nsgotest.Locale("en"), nsgotest.Environment(env))
		if got := app.Find("id:today").Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the page is dark %v", dark, got)
		}
		if got := core.Color(app.FindMounted("id:tab-bar").NativeProps["background"].(float64)).Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the tab bar is dark %v", dark, got)
		}
	}
}

// TestWeUIShell shows WeUI's tab bar along the bottom and keeps each
// section's state as the user moves between them.
func TestWeUIShell(t *testing.T) {
	if target := nsgotest.Target(); target != "" {
		t.Skip("a target is the device it runs on, and none runs mini programs")
	}
	app := nsgotest.Start(t, Root(weui.Look{}), nsgotest.Locale("en"), miniProgram)
	if y := origin(app.Find("id:tab-focus")).Y; y < 600 {
		t.Fatalf("the tab bar is at %v, want it along the bottom", y)
	}
	show(app, "focus")
	app.Press("id:focus-length-15")
	show(app, "today")
	app.Find("id:new-habit")
	show(app, "focus")
	app.Find("id:focus >> text:15:00")
}

// TestWeUIFollowsAppearance draws the WeUI look, its page and its tab
// bar, in the system's light or dark appearance.
func TestWeUIFollowsAppearance(t *testing.T) {
	if target := nsgotest.Target(); target != "" {
		t.Skip("a target is the device it runs on, and none runs mini programs")
	}
	for _, dark := range []bool{false, true} {
		env := miniProgramEnv
		env.Dark = dark
		app := nsgotest.Start(t, Root(weui.Look{}), nsgotest.Locale("en"), nsgotest.Environment(env))
		if got := app.Find("id:today").Parent.Parent.Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the page is dark %v", dark, got)
		}
		if got := app.Find("role:tablist").Style.Background.Dark(); got != dark {
			t.Errorf("with the dark appearance %v, the tab bar is dark %v", dark, got)
		}
	}
}

// scrollOf is the scroll view the view selector names is in.
func scrollOf(t *testing.T, app *nsgotest.App, selector string) *nsgotest.View {
	t.Helper()
	for v := app.FindMounted(selector); v != nil; v = v.Parent {
		if v.Kind == nsgotest.KindScroll {
			return v
		}
	}
	t.Fatalf("%s is in no scroll view", selector)
	return nil
}

// TestSectionsKeepTheirOwnScroll scrolls Statistics and switches to
// Settings, which opens at its top.
func TestSectionsKeepTheirOwnScroll(t *testing.T) {
	eachLook(t, func(t *testing.T, app *nsgotest.App) {
		if strings.HasSuffix(t.Name(), "/watch") {
			t.Skip("a watch's sections share one scroll view")
		}
		show(app, "statistics")
		app.ScrollIntoView("id:focus-time")
		if y := scrollOf(t, app, "id:focus-time").Offset.Y; y <= 0 {
			t.Fatalf("Statistics is scrolled to %v, want down", y)
		}
		show(app, "settings")
		if y := scrollOf(t, app, "id:language").Offset.Y; y != 0 {
			t.Errorf("Settings opens scrolled to %v, want its top", y)
		}
	}, nsgotest.Storage(seed(t, "en")))
}

// TestEditorOpensAtItsTop scrolls the editor of one habit and opens
// another's, once the first is gone and while it still goes: each opens
// at its top with its own name.
func TestEditorOpensAtItsTop(t *testing.T) {
	for _, settle := range []time.Duration{time.Second, 0} {
		t.Run(settle.String(), func(t *testing.T) {
			eachLook(t, func(t *testing.T, app *nsgotest.App) {
				// The form is taller than the window, which keeps its width.
				window := app.Find("id:today")
				for window.Parent != nil {
					window = window.Parent
				}
				app.Resize(window.Frame.Size.Width, min(window.Frame.Size.Height, 420))
				open := func(button, name string) {
					app.Press("id:" + button)
					app.Advance(time.Second)
					if y := scrollOf(t, app, "id:habit-name").Offset.Y; y != 0 {
						t.Errorf("%s opens the editor scrolled to %v, want its top", button, y)
					}
					if got := app.FindMounted("id:habit-name").Text; got != name {
						t.Errorf("%s opens the editor on %q, want %q", button, got, name)
					}
				}
				leave := func() {
					app.Press("id:habit-cancel")
					app.Advance(settle)
				}
				open("habit-read-edit", "Read")
				app.Type("id:habit-name", "Changed")
				app.ScrollIntoView("id:habit-delete")
				if y := scrollOf(t, app, "id:habit-name").Offset.Y; y <= 0 {
					t.Fatalf("the editor is scrolled to %v, want down", y)
				}
				leave()
				open("habit-water-edit", "Drink water")
				app.ScrollIntoView("id:habit-delete")
				leave()
				open("new-habit", "")
			}, nsgotest.Storage(seed(t, "en")))
		})
	}
}
