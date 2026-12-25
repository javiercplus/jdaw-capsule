# jdaw-capsule
<img width="960" height="640" alt="image" src="https://github.com/user-attachments/assets/6594a53b-9911-4526-9c09-dc70ff20f287" />

Portable environment manager for Linux music production. Sets up a local Wine prefix, helps install REAPER and yabridge, and manages Windows VST plugins for use with Linux DAWs.

Built with Go + miqt (Qt) and embeds its icon and font.

## Features

- **Portable Wine environment** (Wine 7.22 staging) under `~/.local/share/jdaw/`.
- **Install/uninstall flows** for Wine, REAPER, yabridge, Bitwig Studio, Tracktion Waveform and Ardour.
- **Multi-DAW launcher** from the Start tab: REAPER, Bitwig Studio, Ardour, Tracktion Waveform, plus system/Flatpak DAWs (Audacity, LMMS, Qtractor) and a custom binary.
- **Isolated portable Flatpak installs** for Bitwig Studio and Ardour using a dedicated `FLATPAK_USER_DIR` inside the JDAW directory.
- **Portable `.deb` / `.tar` extraction** with `ar` + `tar` (no `apt`/`dpkg` required).
- **Yabridge integration**: creates the `~/.local/share/yabridge` symlink, registers the Windows plugins folder and syncs plugins before launching the DAW.
- **Runtime & installer logs** tab with copy/clear actions.
- **Settings** for audio backend (Automatic/PipeWire/JACK), Windows plugins folder, theme, font, window size and default DAW.

## Usage

```bash
make build
./jdaw-capsule-gui
```

The GUI is organized in tabs: **Start**, **Settings**, **Windows VSTs**, **Install Wine**, **Install DAWs**, **Install yabridge**, **Logs** and **About**.

## Requirements

- Go 1.27+
- Qt 6 (miqt dependencies)
- Wine (for Windows VSTs/yabridge)
- `xdg-open` (to open directories from the UI)
- `ar` and `tar` (for portable `.deb`/`.tar` DAW installs)
- `flatpak` (for portable Flatpak installs of Bitwig Studio and Ardour)

## License

BSD-3-CLAUSE
