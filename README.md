# jdaw-capsule
<img width="1233" height="698" alt="image" src="https://github.com/user-attachments/assets/8f99797e-1911-4fa4-9e67-82f94cf99097" />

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

### AppImage (AnyLinux)

A portable AnyLinux AppImage (bundled glibc and loader, DwarFS + uruntime, built with `quick-sharun`) can be produced with the **AnyLinux AppImage** GitHub Actions workflow (`Actions` → `AnyLinux AppImage` → `Run workflow`). It currently builds an x86_64 artifact and publishes it to the `latest` release (aarch64 can be re-enabled in the workflow matrix).

To build it locally on Arch Linux:

```bash
sh ./packaging/anylinux-appimage.sh
```

The output is written to `dist/jdaw-capsule-<arch>.AppImage`. The build follows the [pkgforge-dev Anylinux AppImages](https://github.com/pkgforge-dev/Anylinux-AppImages) rules: Arch Linux only, app installed to `/usr` before deployment, and all dependencies deployed by `quick-sharun`. The AppImage bundles both the Qt 5 X11 (`xcb`) and Wayland platform plugins, so it runs natively on Wayland sessions as well as under X11/XWayland.

## Requirements

- Go 1.27+
- Qt 5 (`qt5-base` on Arch; miqt `qt` bindings)
- Wine (for Windows VSTs/yabridge)
- `xdg-open` (to open directories from the UI)
- `ar` and `tar` (for portable `.deb`/`.tar` DAW installs)
- `flatpak` (for portable Flatpak installs of Bitwig Studio and Ardour)

Building the AppImage additionally requires an Arch Linux system (or the `ghcr.io/pkgforge-dev/archlinux` container).

## License

BSD-3-CLAUSE
