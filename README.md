<h1 align="center">Cadence</h1>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="Blog" src="https://img.shields.io/badge/Blog-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub Sponsors" src="https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  A habit tracker and focus timer, written once in Go with <a href="https://github.com/nsgo-dev/nsgo">NSGo</a>, that looks native on nine platforms: Liquid Glass on Apple devices, Material 3 on Android, Fluent 2 on Windows, libadwaita on Linux, and more.
</p>

## Features

- Track daily and weekly habits, and check them in from a Today list.
- Focus with a Pomodoro-style timer that checks a habit in when it ends.
- See streaks, a calendar heat map and focus time as charts.
- Get reminders, a home screen widget, a Live Activity, a tray timer or a watch app, wherever the platform has one.
- Runs on iOS and iPadOS, macOS, watchOS, Android, Windows, Linux, the web, HarmonyOS and as a WeChat mini program.
- Keeps every record on the device, with no account.

## Install

Cadence is in early development and has no release yet. Run it from source, as [Development](#development) shows.

## Getting started

1. Add a habit, with how often you want to do it and when to be reminded.
2. Check it in from Today when you have done it.
3. Start a focus session, tied to a habit or on its own. On a desktop, Ctrl+Alt+Shift+F (Command+Option+Shift+F on a Mac) starts or finishes one from any app.
4. Open Statistics to see your streaks and focus time.

## Development

Install [Go](https://go.dev/dl/) 1.27.5 or later and the `nsgo` command, and Xcode for iOS and watchOS. From the repository root:

```sh
nsgo doctor                         # which targets this machine builds and runs
nsgo dev                            # run on this desktop with hot reload
nsgo dev -target web                # run in a browser
nsgo dev -target ios_simulator      # also watchos_simulator, android, harmonyos or miniprogram_wechat
nsgo test                           # run the tests
```

Read [ARCHITECTURE.md](ARCHITECTURE.md) and [AGENTS.md](AGENTS.md) before changing code.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in Cadence by you, as defined in the Apache-2.0 license, shall be licensed under Apache-2.0, without any additional terms or conditions.
