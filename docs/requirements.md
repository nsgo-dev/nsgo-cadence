# Cadence requirements

Cadence is a habit tracker and focus timer. It shows what NSGo can do: one Go codebase that runs on nine platforms, each in its own design language, using the platform services a real app needs.

## Goals

- Show NSGo to developers who are evaluating it, through an app they can install or open in a browser and use every day.
- On each platform, look and navigate the way that platform's own apps do.
- Use each platform's services where the platform has them, instead of a lowest common denominator.

## Users

- Developers evaluating NSGo, who compare the platforms side by side.
- Anyone who wants a simple, private habit tracker and focus timer.

## Platforms and design languages

| Platform | Design language |
| --- | --- |
| iOS and iPadOS, macOS, watchOS | Apple's Human Interface Guidelines, with Liquid Glass |
| Android | Material 3 Expressive |
| Windows | Fluent 2 |
| Linux | GNOME's HIG, as libadwaita draws it |
| Web | A modern web app look, based on shadcn/ui |
| HarmonyOS | HarmonyOS Design |
| WeChat mini program | WeUI |

HarmonyOS and the WeChat mini program are experimental in NSGo. They ship in the first version but may have gaps NSGo has not closed.

## First version

### Habits

- Create, edit and delete habits: name, icon, color, a daily or weekly target, and a reminder time.
- A Today list of the habits due today, where a tap checks in and another undoes it.

### Focus

- A focus timer in the Pomodoro style: start, pause, resume and finish.
- A session can be tied to a habit, and finishing it checks that habit in.

### Statistics

- Current and longest streaks per habit.
- A calendar heat map of check-ins.
- Completion rates and focus time as charts.

### Platform services

| Service | Platforms |
| --- | --- |
| Reminder notifications | Every platform that has notifications |
| Today's progress as a widget | iOS, macOS, Android |
| The running focus timer as a Live Activity and in the Dynamic Island | iOS |
| The running focus timer as a Live Update | Android |
| Haptic feedback on check-in and timer events | iOS, Android |
| A tray icon with the timer and quick check-in | macOS, Windows, Linux |
| A global shortcut to start or stop focus | macOS, Windows, Linux |
| Today's check-ins and the focus timer on the wrist | watchOS |

### Settings

- Light and dark appearance, following the system.
- Reminders on or off.
- Language: English and Simplified Chinese.

### Data

- All data stays on the device. There is no account and no server.

## Not in the first version

- Sync across devices, including between the watch and the phone; the watch keeps its own data.
- Accounts and any backend service.
- Social features, leaderboards and sharing check-ins.
- In-app purchases or paid features.
- App store releases. The first version ships downloadable builds and a web demo.
- tvOS, App Clips, mini programs other than WeChat's, and mini games.
