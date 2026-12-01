# Betterdeej

Betterdeej is a fork of [**deej** by Omri Harel](https://github.com/omriharel/deej), an open-source hardware volume mixer for Windows and Linux PCs. For everything about the project itself (features, hardware, schematics, bill of materials, build guide, slider mapping, FAQ), please see the [original repository](https://github.com/omriharel/deej).

## Changes in this fork

All additions are Windows only.

- **`deej.games` slider target:** controls the volume of all automatically detected games. A session counts as a game if its output device or executable path matches the `game_detection` block in `config.yaml` (`devices`, `paths`, `exclude`; lowercase substring match, `exclude` always wins). When a slider uses `deej.games`, detected games are excluded from `deej.unmapped`.
- **Automatic game routing:** detected games can be sent to a virtual cable output (default: VB-Audio Cable). Toggle it in the tray menu ("Auto change game audio output device") and set the target with `game_routing.target_device`. It uses an undocumented Windows API and needs Windows 10 21H2 or newer.
- **Settings page:** the tray entry "Settings…" opens a browser-based page on a local loopback server to edit `config.yaml` (comments are preserved, output devices and COM ports are listed automatically).
- **Restructured default config:** `config.yaml` is organised into clearly commented sections.

Releases of this fork: [Betterdeej releases](https://github.com/burni2001/Betterdeej/releases).

## How to run

### Requirements

#### Windows

- Windows. That's it

#### Linux

- Install `libgtk-3-dev`, `libappindicator3-dev` and `libwebkit2gtk-4.0-dev` for system tray support. Pre-built Linux binaries aren't currently released, so you'll need to [build from source](#building-from-source). If there's demand for pre-built binaries, please [let me know](https://discord.gg/nf88NJu)!

### Download and installation

- Head over to the [releases page](https://github.com/burni2001/Betterdeej/releases) and download the [latest version](https://github.com/burni2001/Betterdeej/releases/latest)'s executable and configuration file (`deej.exe` and `config.yaml`)
- Place them in the same directory anywhere on your machine
- (Optional, on Windows) Create a shortcut to `deej.exe` and copy it to `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup` to have deej run on boot

### Building from source

If you'd rather not download a compiled executable, or want to extend deej or modify it to your needs, feel free to clone the repository and build it yourself. All you need is a Go 1.14 (or above) environment on your machine. If you go this route, make sure to check out the [developer scripts](./pkg/deej/scripts).

Like other Go packages, you can also use the `go get` tool: `go get -u github.com/omriharel/deej`. Please note that the package code now resides in the `pkg/deej` directory, and needs to be imported from there if used inside another project.

If you need any help with this, please [join our Discord server](https://discord.gg/nf88NJu).

## Community

[![Discord](https://img.shields.io/discord/702940502038937667?logo=discord)](https://discord.gg/nf88NJu)

deej is a relatively new project, but a vibrant and awesome community is rapidly growing around it. Come hang out with us in the [deej Discord server](https://discord.gg/nf88NJu), or check out a whole bunch of cool and creative builds made by our members in the [community showcase](./community.md).

The server is also a great place to ask questions, suggest features or report bugs (but of course, feel free to use GitHub if you prefer).

### Contributing

Please see [`docs/CONTRIBUTING.md`](./docs/CONTRIBUTING.md).

## License

deej is released under the [MIT license](./LICENSE).
