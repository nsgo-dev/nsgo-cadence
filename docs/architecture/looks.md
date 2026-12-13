# Looks

A look is one design language's implementation of the component contract in `look/`. Screens describe what they show, and the look decides how it looks, where it sits and how it moves on its platform.

## The contract

- Components are semantic: a list of rows, a primary action, a progress ring, a section header, a sheet. Screens never pass colors, sizes, radii or fonts.
- The navigation shell is part of the contract. Screens name their top-level sections, and each look arranges them its own way.
- Grow the contract only when a screen needs something no component can express. Add it to every look in the same change, so no build breaks.

## Choosing the look

`look/selected/` has one file per look, each behind a build constraint, and links exactly one look into a build.

| Look | Build constraint |
| --- | --- |
| `apple` | `darwin`, or `ios` (which includes the watch, built with `nsgowatch`) |
| `material` | `android` |
| `fluent` | `windows` |
| `adwaita` | `linux && !android` |
| `web` | `js && wasm && !nsgominiprogram && !nsgoharmony` |
| `harmony` | `nsgoharmony` |
| `weui` | `nsgominiprogram` |

Go's `linux` constraint also matches Android, so `adwaita` excludes it. HarmonyOS and the mini program build as WebAssembly, so `web` excludes their tags.

## Building a look

- Build on `base`, NSGo's unstyled components, and style them for the design language. NSGo's own `ui` package is close to the web look, so `look/web` wraps it with shadcn/ui's neutral theme in `theme.yaml`. The other looks don't use it.
- Use the platform's native control where NSGo offers one, as `mobile.TabBar` with Liquid Glass on iOS or Material on Android, and `core.SystemSwitch`.
- Follow the system's light and dark appearance, and read colors where NSGo reruns styles, so a change restyles in place.
- The Material look takes the device's dynamic colors where Android has them, and Material 3's baseline scheme elsewhere. Habits keep the colors their user chose.
- A look that needs its window opened a certain way gives `nsgo.Run` its options through `look/selected`'s `Options`.
- Windows draws Mica only behind a window started with it, so the Fluent look asks for it there and leaves its background clear while the window shows the material.
- libadwaita windows have no system title bar, so the Adwaita look opens without one. Each pane draws its own header bar, and NSGo places GNOME's window buttons as the desktop's layout puts them.
- The Adwaita look takes upstream libadwaita's colors and GNOME's default blue accent. Distributions restyle libadwaita, as Ubuntu does with Yaru, and NSGo does not report the user's accent color on Linux, so neither shows yet.
- NSGo's HarmonyOS host draws the tab bar but no other native control and reaches no HarmonyOS Symbols, so the HarmonyOS look draws its switch on `base` and takes NSGo's Lucide symbols, whose rounded strokes come closest.
- HarmonyOS reports itself as Android, so the screens' tests run the HarmonyOS look in Android's environment.
- A mini program's host draws only WeChat's navigation bar, so the WeUI look draws WeUI's tab bar, switch, action sheet and half-screen dialog on `base`, as WeUI itself draws them in CSS.
- WeChat's navigation bar names the app, and each page opens with WeUI's page title, as WeUI's own pages do.
- No target tests a mini program, and its render layer draws the web's CSS, so the WeUI look's screenshots run on the web target.
- Take motion from the design language as well, such as springs on Apple platforms and Material's expressive motion on Android.
- A look embeds `plain.Look` and overrides each component as it draws it. Replace a placeholder only with the design language's own form; never style the placeholder, which every unfinished look shares.
- On a device, `nsgo test -target` runs the screens' tests only in the looks that target ships.
- Keep the test IDs the contract's comments name, such as each option's, so the screens' tests run in every look. The system draws a native tab bar's tabs, so a look that uses one names the bar `tab-bar`, and the tests choose its tabs with `SelectTab`.
- Native controls and Liquid Glass follow the system's appearance, not one a test pins, so check them in dark by switching the simulator's or the Mac's appearance.
- A watch is always dark, so the Apple look forces dark there and is checked in dark only. Its scroll view glides on after a test's drag, so tests on the watch press only what shows without scrolling.

## Shells

| Look | Shell |
| --- | --- |
| `apple` | A Liquid Glass tab bar on iPhone, a sidebar on iPad and Mac, and a vertical page list on the watch |
| `material` | A navigation bar on phones and a navigation rail on wide windows |
| `fluent` | A left navigation pane |
| `adwaita` | A view switcher in the header bar, a bar along the bottom on narrow windows, and a split view on wide windows |
| `web` | A sidebar that collapses into a bottom bar on narrow windows |
| `harmony` | A bottom tab bar |
| `weui` | A bottom tab bar |
