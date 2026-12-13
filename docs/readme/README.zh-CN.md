<h1 align="center">Cadence</h1>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="博客" src="https://img.shields.io/badge/%E5%8D%9A%E5%AE%A2-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub 赞助" src="https://img.shields.io/badge/GitHub%20%E8%B5%9E%E5%8A%A9-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  一款习惯打卡与专注计时应用，用 Go 和 <a href="https://github.com/nsgo-dev/nsgo">NSGo</a> 只写一份代码，在九个平台上都是原生的样子：Apple 设备上是 Liquid Glass，Android 上是 Material 3，Windows 上是 Fluent 2，Linux 上是 libadwaita，等等。
</p>

## 功能

- 记录每天或每周的习惯，在"今天"列表里打卡。
- 用番茄钟式的计时器专注，结束时自动为关联的习惯打卡。
- 查看连续天数、打卡日历热力图和专注时长图表。
- 平台支持的地方，还有提醒通知、桌面小组件、Live Activity、托盘计时和手表应用。
- 支持 iOS 和 iPadOS、macOS、watchOS、Android、Windows、Linux、Web、HarmonyOS 和微信小程序。
- 所有记录都只存在本机，不需要账号。

## 安装

Cadence 还在早期开发中，尚未发布。请按[开发](#开发)一节从源码运行。

## 开始使用

1. 添加一个习惯，设好频率和提醒时间。
2. 完成后在"今天"里打卡。
3. 开始一次专注，可以关联某个习惯，也可以单独计时。在桌面上，在任何应用里按 Ctrl+Alt+Shift+F（Mac 上是 Command+Option+Shift+F）都能开始或结束专注。
4. 打开"统计"查看连续天数和专注时长。

## 开发

安装 [Go](https://go.dev/dl/) 1.27.5 或更高版本和 `nsgo` 命令；构建 iOS 和 watchOS 还需要 Xcode。在存储库根目录运行：

```sh
nsgo doctor                         # which targets this machine builds and runs
nsgo dev                            # run on this desktop with hot reload
nsgo dev -target web                # run in a browser
nsgo dev -target ios_simulator      # also watchos_simulator, android, harmonyos or miniprogram_wechat
nsgo test                           # run the tests
```

修改代码前请先阅读 [ARCHITECTURE.md](../../ARCHITECTURE.md) 和 [AGENTS.md](../../AGENTS.md)。

## 许可证

本项目采用 [Apache License 2.0](../../LICENSE) 许可。

除非你另有明确声明，你有意提交以纳入 Cadence 的任何贡献（按 Apache-2.0 许可证的定义）均按 Apache-2.0 许可，不附加任何其他条款或条件。
