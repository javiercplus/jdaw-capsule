# Contributing to jdaw-capsule

Thanks for your interest in contributing! This project aims to provide a portable Linux music-production environment for DAWs, Wine and yabridge.

## Ways to contribute

- Report bugs using the **Bug report** issue template.
- Suggest features or new DAW integrations using the **Feature request** template.
- Improve documentation (`README.md`, `DEV.md`, `CONTRIBUTING.md`).
- Submit pull requests for bug fixes, UI improvements or backend features.

## Prerequisites

To build and test locally you need:

- Go 1.27+
- Qt 5 (`qt5-base` on Arch) and the `miqt` dependencies
- `make`
- Wine (for manually testing Windows VSTs and yabridge)
- `ar` and `tar` (for portable `.deb`/`.tar` DAW installs)
- `flatpak` (optional, for portable Flatpak DAWs)
- `xdg-open` (optional, for opening folders from the UI)

## Getting started

1. Fork the repository and clone your fork:
   ```bash
   git clone git@github.com:<your-user>/jdaw-capsule.git
   cd jdaw-capsule
   ```
2. Create a descriptive branch:
   ```bash
   git checkout -b fix/start-tab-error
   ```
3. Build and run:
   ```bash
   make build
   ./jdaw-capsule-gui
   ```
4. Read `DEV.md` for an overview of the architecture and GUI patterns.

## Coding guidelines

- Format Go code with `make fmt` and run `make vet` before opening a PR.
- Keep the UI responsive: never run blocking I/O, downloads or extraction on the Qt main thread. Use a goroutine and poll completion with a `QTimer`; prefer the existing helpers in `gui/async_util.go` (`runAsyncAction`, `runAsyncInstall`).
- Report progress from backend operations through `env.Logf(...)` so it appears in the **Logs** tab.
- Resolve paths through `backend.Environment` instead of hardcoding directories.
- Persist user preferences through `Environment.SaveConfig()`.
- Keep changes focused and consistent with the existing code style.
- Do not commit build artifacts, VST plugins or other generated binaries (see `.gitignore`).
- Document user-facing changes in `README.md` and architectural changes in `DEV.md` when relevant.

## Validation

Before submitting a pull request:

```bash
make fmt
make vet
make build
```

If you add or modify backend logic, run any relevant tests:

```bash
go test ./...
```

When possible, manually verify the affected flow (install/uninstall Wine, DAWs or yabridge; launch from the Start tab; check the Logs tab) and mention what you tested in the PR description.

## Pull requests

- Fill in the PR template completely.
- Link the related issue when applicable (for example, `Fixes #123`).
- Include screenshots or short recordings for UI changes.
- Keep each PR scoped to a single change or feature.
- Be responsive to review feedback.

## Reporting bugs and requesting features

Use the issue templates on GitHub. For bugs, include:

- Distribution and version, and whether you use Wayland or X11.
- The selected DAW and its version.
- The exact steps that reproduce the problem.
- Relevant messages from the **Logs** tab (remove any personal information first).

## License

By contributing, you agree that your contributions are licensed under the BSD-3-Clause license used by this project.
