# Cadence architecture

Cadence is one Go app on [NSGo](https://github.com/nsgo-dev/nsgo) that builds for nine platforms. Its habits, focus sessions and statistics are written once. Its screens are also written once, against a contract of semantic components. Each design language implements that contract in a look package, built on NSGo's unstyled `base` components, and each build links only its platform's look. [Requirements](docs/requirements.md) list what the app does and which look each platform gets.

## Code map

| Path | Responsibility |
| --- | --- |
| `nsgo.yaml`, `main.go` | The project file and the entry point, which hands the selected look to the screens and opens the window as it asks |
| `model/` | Habits, check-ins, focus sessions, streaks and statistics, in plain Go |
| `store/` | Keeps the model and the settings in the app's storage, migrates older versions and gives them to the screens as signals |
| `screens/` | Today, the habit editor, focus, statistics and settings, written against `look` |
| `look/` | The contract: the components and the navigation shell every look provides |
| `look/apple`, `look/material`, `look/fluent`, `look/adwaita`, `look/web`, `look/harmony`, `look/weui` | One design language each |
| `look/selected/` | Picks the platform's look by build constraint |
| `look/internal/plain` | A placeholder of every component on `base`, which a look embeds and draws until it has its own |
| `services/` | Notifications, widgets, Live Activities, haptics, tray and global shortcuts, each a no-op where the platform lacks it |
| `resources/` | What every package carries: the message catalogs in English and Simplified Chinese (`resources/locales`) and other files read at run time |
| `assets/` | The app icon: an Icon Composer project, and a PNG exported from it for the targets that cannot use one |

## Boundaries

- `model/` imports nothing from NSGo and never reads the clock, so its rules are tested without a screen.
- Screens import `look/` and never a look package. Only `look/selected/` names one.
- A look decides how a component looks and behaves, never what the app does. Data and actions come from the screens.
- Build constraints choose the look, not `Env.OS` at runtime. This keeps the WeChat mini program within its 2 MB package limit and keeps each binary small.
- Inside a look, the device decides the layout: the Apple look serves iPhone, iPad, Mac and Apple Watch by idiom and window width.
- Screens never branch on the platform. A missing service is a no-op in `services/`, and a look leaves out controls its platform cannot use.
- Prefer the platform's own control where NSGo offers one, such as the system tab bar or switch, over drawing an imitation.

## Core flows

**Check-in.** A screen asks the store to check a habit in. The store applies the model's rules and saves the result, and the screens update through their signals. `services/` then refreshes the widget and reschedules that habit's reminders.

**Reminders.** The app asks for notifications when the user first turns a habit's reminder on, never at launch. `services/` schedules one notification per habit per day for the week ahead, so reminders come while the app is closed, and replaces them whenever the habits, check-ins, day or settings change.

**Focus.** Starting a session stores its start time and length rather than a ticking counter, so the timer survives a restart. The screen, tray, Live Activity, Live Update and watch each draw the remaining time from that state. Finishing a session tied to a habit checks it in through the check-in flow.

## Data and state

- All data lives in the app's own NSGo storage on the device, as versioned JSON. NSGo caps it at 5 MB, far more than years of check-ins need.
- `store/` is the only writer. Screens read the model and the settings through the store's signals.
- Settings live apart from the model, so neither's version moves with the other.
- A version newer than the app's own is left untouched: the store refuses changes rather than overwrite it.
- The watch app keeps its own store. Nothing syncs between devices.
- Widgets and Live Activities receive what they show from the app. They never read the store.

## Open questions

- Where the web demo is hosted.
- The bundle identifier and signing for Apple, Android, HarmonyOS and the WeChat mini program.

## Verification

- Unit tests cover the model's rules: streaks, weekly targets, statistics and migrations.
- `nsgotest` tests use the screens as a user does, headless and on each target.
- Whether a look matches its design language needs a person to compare screenshots on each platform, in light and dark.

## Subjects

| Document | When to read |
| --- | --- |
| [Looks](docs/architecture/looks.md) | Changing the component contract, adding a look or changing one |
