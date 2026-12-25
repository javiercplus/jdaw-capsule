# DEV.md

Guide for developers working on the `jdaw-capsule` project.

## Architecture

`jdaw-capsule` is a Go application with a GUI built using the `miqt` bindings for Qt (PySide-like syntax in Go).
The goal of this application is to act as a portable environment launcher for DAWs on Linux, currently targeting REAPER by default and also supporting Bitwig Studio, Ardour, Tracktion Waveform, system/Flatpak DAWs and custom binaries, while setting up `yabridge` to manage Windows VSTs.

### Directory Structure

* `backend/` - Contains the logic that interfaces with the system (environment setup, config, downloads, DAW resolution/launching, uninstallers, logging).
  * `environment.go` - `Environment` state, paths, config load/save, Wine/REAPER/yabridge downloads and plugin discovery.
  * `daws.go` - DAW catalog (`DAWOptions`), `ResolveDAW`/`LaunchDAW`, portable Flatpak and `.deb`/`.tar` installers, install checks and uninstallers.
  * `logger.go` - Thread-safe `LogBuffer` ring buffer used by the Logs tab.
* `gui/` - Contains all GUI components constructed using `miqt`.
  * `mainwindow.go` - Builds and wires all tabs.
  * `tab_start.go`, `tab_settings.go`, `tab_vsts.go`, `tab_about.go` - Core tabs.
  * `tab_install.go`, `tab_install_reaper.go`, `tab_install_yabridge.go` - Install/uninstall flows for Wine, DAWs and yabridge.
  * `tab_logs.go` - Runtime/installer log viewer.
  * `async_util.go` - Background task helpers.
* `asset/` - Contains embedded assets like icons and the default font.
* `test/` - Local VST test fixtures (binaries are git-ignored; not required to build).
* `main.go` - Entry point that initializes the environment and GUI.

## Core Components

### `backend.Environment`
This structure resolves paths and acts as the state manager.
* **JDAWDir**: Resolves to `~/.local/share/jdaw/`. This acts as the container where Wine, DAWs, Flatpak data and yabridge are installed.
* **WinePrefix**: `~/.local/share/jdaw/data`.
* **ReaperDir**: `~/.local/share/jdaw/reaper_linux_x86_64/REAPER`.
* **BitwigDir**, **WaveformDir**, **ArdourDir**: Portable install destinations for each DAW.
* **FlatpakDir**: Isolated `FLATPAK_USER_DIR` (`~/.local/share/jdaw/flatpak`) for portable Flatpak installs.
* **ConfigPath**: `~/.local/share/jdaw/config.json`.
* **Config**: Audio backend, Windows plugins dir, theme, font, `SelectedDAW` and `CustomDAWPath`.
* **Logs**: `*LogBuffer` (2000 lines) accessible through `env.Logf(...)`.

### DAW resolution and launching (`backend/daws.go`)
* `DAWOptions()` defines the selectable DAWs shown in Settings: REAPER, Bitwig Studio, Ardour, Audacity, LMMS, Tracktion Waveform, Qtractor and Custom.
* `ResolveDAW()` returns a `ResolvedDAW` (`Name`, `Binary`, `Args`, `LibraryDirs`, `Source`) searching portable installs, portable Flatpak store, system PATH/Flatpak, or the configured custom binary.
* `LaunchDAW()` (also called via `LaunchReaper()`) syncs yabridge, builds the environment (`buildLaunchEnv`: PATH, `WINEPREFIX`, `LD_LIBRARY_PATH`, `FLATPAK_USER_DIR`, XWayland vars) and starts the DAW asynchronously; wraps with `pw-jack` when PipeWire/JACK is available.
* Portable installs:
  * Flatpak apps are installed with `--user` into `FLATPAK_USER_DIR`, never touching the system Flatpak store.
  * `.deb` packages are unpacked manually with `ar` + `tar` (`extractDeb`) without `apt`/`dpkg`.
  * `.tar` archives for Ardour are extracted with `tar`.
* Each DAW has paired `Is<DAW>Installed()` / `Uninstall<DAW>()` helpers used by the UI.

### GUI Tabs
* `tab_start.go`: Landing tab. Shows selected DAW, Wine, plugins, audio backend and `WINEPREFIX`; verifies the selected DAW via `ResolveDAW()` and launches it asynchronously. Exposes `refreshInfo()` so the main window can refresh it when the tab becomes active.
* `tab_settings.go`: Inside a `QScrollArea`; includes the **DAW Launcher** group (combo box persisted to config, custom binary picker), audio backend, plugins folder, theme, font and window size.
* `tab_install.go`: Install/uninstall Wine, with an option to remove the Wine prefix (`data/`) on uninstall.
* `tab_install_reaper.go`: Builds the **Install DAWs** tab (`CreateTabInstallDAWs`, aliased by `CreateTabInstallReaper`). Uses `addDAWCard` to render a card per DAW (REAPER, Bitwig Studio, Tracktion Waveform, Ardour) with install options, status detection and uninstall buttons.
* `tab_install_yabridge.go`: Install/uninstall yabridge.
* `tab_logs.go`: Polls `env.Logs` version every 300 ms, displays the log in a monospace read-only editor, and offers Copy/Clear buttons.
* `async_util.go`: `runAsyncInstall` and the generalized `runAsyncAction` run blocking work in a goroutine and monitor it with a `QTimer` (100 ms) so dialogs and buttons interact safely with the Qt event loop. `confirmUninstall` shows a Yes/No confirmation dialog.

## Working with the GUI

When adding new buttons or asynchronous actions, ensure they do not block the main thread.
If you need to execute blocking operations (like downloading a file or running `tar`), use a goroutine and communicate its completion back to the main thread via a channel polled by a `qt.NewQTimer()`. Prefer `runAsyncAction` so buttons are disabled/re-enabled and labels updated consistently.

Use `env.Logf(...)` to surface progress from backend operations in the Logs tab.

## Build Instructions

To build the application, run:
```bash
make
```

Ensure you have the required Qt dependencies installed as defined by `miqt`.
