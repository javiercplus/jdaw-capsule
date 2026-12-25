package gui

import (
	"jdaw-capsule/backend"
	"os/exec"

	"github.com/mappu/miqt/qt"
)

// CreateTabInstallDAWs builds the portable DAW installer/uninstaller tab.
func CreateTabInstallDAWs(env *backend.Environment, statusBar *qt.QStatusBar) *qt.QWidget {
	outer := qt.NewQWidget(nil)
	outerLayout := qt.NewQVBoxLayout(outer)
	outerLayout.SetContentsMargins(8, 8, 8, 8)
	outerLayout.SetSpacing(0)

	scroll := qt.NewQScrollArea(outer)
	scroll.SetWidgetResizable(true)
	scroll.SetFrameShape(qt.QFrame__NoFrame)

	container := qt.NewQWidget(nil)
	layout := qt.NewQVBoxLayout(container)
	layout.SetContentsMargins(16, 16, 16, 16)
	layout.SetSpacing(14)

	smallFont := qt.NewQFont()
	smallFont.SetPointSize(9)

	// 1. REAPER
	addDAWCard(
		container,
		layout,
		"REAPER v7.82 (Default)",
		"Portable Linux x86_64 build from reaper.fm/files/7.x/reaper782_linux_x86_64.tar.xz",
		"Install path: "+env.ReaperDir,
		smallFont,
		func() (bool, string) {
			if env.IsReaperInstalled() {
				return true, "Installed in JDAW"
			}
			return false, "Not installed"
		},
		"Install REAPER",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			runAsyncAction(container, "REAPER", "Downloading and extracting REAPER...", "Installing REAPER...", statusLabel, statusBar, btns,
				func() error { return env.DownloadReaper(nil) },
				"REAPER installed successfully!",
				func(err error) { refresh() },
			)
		},
		"",
		nil,
		"Uninstall",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			if !confirmUninstall(container, "REAPER") {
				return
			}
			runAsyncAction(container, "Uninstall REAPER", "Removing REAPER...", "Uninstalling REAPER...", statusLabel, statusBar, btns,
				func() error { return env.UninstallReaper() },
				"REAPER uninstalled.",
				func(err error) { refresh() },
			)
		},
	)

	// 2. Bitwig Studio (Flatpak Portable or .deb)
	addDAWCard(
		container,
		layout,
		"Bitwig Studio (Portable Flatpak or .deb)",
		"Installs com.bitwig.BitwigStudio isolated in JDAW (FLATPAK_USER_DIR), or unpacks a local .deb with ar + tar.",
		"Install paths: "+env.FlatpakDir+" | "+env.BitwigDir,
		smallFont,
		func() (bool, string) {
			if env.IsPortableFlatpakInstalled(backend.BitwigFlatpakID) {
				return true, "Installed in JDAW (portable Flatpak)"
			}
			if env.IsBitwigInstalled() {
				return true, "Installed in JDAW (portable .deb)"
			}
			if _, err := exec.LookPath("bitwig-studio"); err == nil {
				return false, "Detected on system PATH (portable not installed)"
			}
			return false, "Not installed"
		},
		"Install (Flatpak Portable)",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			runAsyncAction(container, "Bitwig Studio", "Installing com.bitwig.BitwigStudio into JDAW Flatpak store...", "Installing Bitwig Studio...", statusLabel, statusBar, btns,
				func() error { return env.InstallPortableFlatpak(backend.BitwigFlatpakID) },
				"Bitwig Studio installed (portable Flatpak)!",
				func(err error) { refresh() },
			)
		},
		"Install from .deb...",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			debPath := qt.QFileDialog_GetOpenFileName4(container, "Select Bitwig Studio .deb", "", "Debian Packages (*.deb);;All Files (*)")
			if debPath == "" {
				return
			}
			runAsyncAction(container, "Bitwig Studio", "Unpacking Bitwig Studio .deb...", "Installing Bitwig Studio...", statusLabel, statusBar, btns,
				func() error { return env.InstallBitwigFromDeb(debPath) },
				"Bitwig Studio installed from .deb!",
				func(err error) { refresh() },
			)
		},
		"Uninstall",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			if !confirmUninstall(container, "Bitwig Studio") {
				return
			}
			runAsyncAction(container, "Uninstall Bitwig Studio", "Removing Bitwig Studio...", "Uninstalling Bitwig Studio...", statusLabel, statusBar, btns,
				func() error { return env.UninstallBitwig() },
				"Bitwig Studio uninstalled.",
				func(err error) { refresh() },
			)
		},
	)

	// 3. Tracktion Waveform Free (.deb portable)
	addDAWCard(
		container,
		layout,
		"Tracktion Waveform Free 14.1.23 (.deb portable)",
		"Downloads waveform14_14.1.23_amd64.deb and unpacks it portably with ar + tar.",
		"Install path: "+env.WaveformDir,
		smallFont,
		func() (bool, string) {
			if env.IsWaveformInstalled() {
				return true, "Installed in JDAW (portable)"
			}
			return false, "Not installed"
		},
		"Install Waveform Free",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			runAsyncAction(container, "Waveform Free", "Downloading and unpacking Waveform Free .deb...", "Installing Waveform Free...", statusLabel, statusBar, btns,
				func() error { return env.DownloadWaveform() },
				"Waveform Free installed successfully!",
				func(err error) { refresh() },
			)
		},
		"",
		nil,
		"Uninstall",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			if !confirmUninstall(container, "Tracktion Waveform Free") {
				return
			}
			runAsyncAction(container, "Uninstall Waveform Free", "Removing Waveform Free...", "Uninstalling Waveform Free...", statusLabel, statusBar, btns,
				func() error { return env.UninstallWaveform() },
				"Waveform Free uninstalled.",
				func(err error) { refresh() },
			)
		},
	)

	// 4. Ardour (Flatpak Portable / Local Archive)
	addDAWCard(
		container,
		layout,
		"Ardour (Portable Flatpak or Local Archive)",
		"Installs org.ardour.Ardour isolated in JDAW (FLATPAK_USER_DIR), or unpacks a local .tar / .deb archive.",
		"Install paths: "+env.FlatpakDir+" | "+env.ArdourDir,
		smallFont,
		func() (bool, string) {
			if env.IsPortableFlatpakInstalled(backend.ArdourFlatpakID) {
				return true, "Installed in JDAW (portable Flatpak)"
			}
			if env.IsArdourPortableInstalled() {
				return true, "Installed in JDAW (portable archive)"
			}
			for _, c := range []string{"ardour9", "ardour8", "ardour7", "ardour6", "ardour"} {
				if _, err := exec.LookPath(c); err == nil {
					return false, "Detected on system (" + c + ")"
				}
			}
			return false, "Not installed in JDAW"
		},
		"Install (Flatpak Portable)",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			runAsyncAction(container, "Ardour", "Installing org.ardour.Ardour into JDAW Flatpak store...", "Installing Ardour...", statusLabel, statusBar, btns,
				func() error { return env.InstallPortableFlatpak(backend.ArdourFlatpakID) },
				"Ardour installed (portable Flatpak)!",
				func(err error) { refresh() },
			)
		},
		"Install from .tar/.deb...",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			archivePath := qt.QFileDialog_GetOpenFileName4(container, "Select Ardour Archive", "", "Archives (*.deb *.tar *.tar.gz *.tar.xz *.tar.bz2);;All Files (*)")
			if archivePath == "" {
				return
			}
			runAsyncAction(container, "Ardour", "Unpacking Ardour archive...", "Installing Ardour...", statusLabel, statusBar, btns,
				func() error { return env.InstallArdourFromArchive(archivePath) },
				"Ardour installed in JDAW!",
				func(err error) { refresh() },
			)
		},
		"Uninstall",
		func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()) {
			if !confirmUninstall(container, "Ardour") {
				return
			}
			runAsyncAction(container, "Uninstall Ardour", "Removing Ardour...", "Uninstalling Ardour...", statusLabel, statusBar, btns,
				func() error { return env.UninstallArdour() },
				"Ardour uninstalled.",
				func(err error) { refresh() },
			)
		},
	)

	layout.AddStretch()
	scroll.SetWidget(container)
	outerLayout.AddWidget(scroll.QWidget)
	return outer
}

// CreateTabInstallReaper is kept as an alias for CreateTabInstallDAWs.
func CreateTabInstallReaper(env *backend.Environment, statusBar *qt.QStatusBar) *qt.QWidget {
	return CreateTabInstallDAWs(env, statusBar)
}

func addDAWCard(
	parent *qt.QWidget,
	parentLayout *qt.QVBoxLayout,
	title string,
	desc string,
	pathText string,
	smallFont *qt.QFont,
	checkInstalled func() (bool, string),
	primaryText string,
	onPrimary func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()),
	secondaryText string,
	onSecondary func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()),
	uninstallText string,
	onUninstall func(statusLabel *qt.QLabel, btns []*qt.QPushButton, refresh func()),
) {
	group := qt.NewQGroupBox(parent)
	group.SetTitle(title)
	cardLayout := qt.NewQVBoxLayout(group.QWidget)
	cardLayout.SetContentsMargins(12, 16, 12, 12)
	cardLayout.SetSpacing(6)

	descLabel := qt.NewQLabel(group.QWidget)
	descLabel.SetText(desc)
	descLabel.SetWordWrap(true)
	cardLayout.AddWidget(descLabel.QWidget)

	pathLabel := qt.NewQLabel(group.QWidget)
	pathLabel.SetText(pathText)
	pathLabel.SetWordWrap(true)
	pathLabel.SetFont(smallFont)
	cardLayout.AddWidget(pathLabel.QWidget)

	statusLabel := qt.NewQLabel(group.QWidget)
	statusLabel.SetWordWrap(true)
	cardLayout.AddWidget(statusLabel.QWidget)

	btnRow := qt.NewQWidget(group.QWidget)
	btnLayout := qt.NewQHBoxLayout(btnRow)
	btnLayout.SetContentsMargins(0, 4, 0, 0)
	btnLayout.SetSpacing(8)

	btnPrimary := qt.NewQPushButton(btnRow)
	btnPrimary.SetText(primaryText)
	btnPrimary.SetMinimumHeight(34)

	var btnSecondary *qt.QPushButton
	if secondaryText != "" && onSecondary != nil {
		btnSecondary = qt.NewQPushButton(btnRow)
		btnSecondary.SetText(secondaryText)
		btnSecondary.SetMinimumHeight(34)
	}

	btnUninstall := qt.NewQPushButton(btnRow)
	btnUninstall.SetText(uninstallText)
	btnUninstall.SetMinimumHeight(34)

	allBtns := []*qt.QPushButton{btnPrimary, btnSecondary, btnUninstall}

	var refresh func()
	refresh = func() {
		installed, msg := checkInstalled()
		statusLabel.SetText("Status: " + msg)
		btnUninstall.SetEnabled(installed)
	}
	refresh()

	btnPrimary.OnClicked(func() {
		onPrimary(statusLabel, allBtns, refresh)
	})
	if btnSecondary != nil {
		btnSecondary.OnClicked(func() {
			onSecondary(statusLabel, allBtns, refresh)
		})
	}
	btnUninstall.OnClicked(func() {
		onUninstall(statusLabel, allBtns, refresh)
	})

	btnLayout.AddWidget(btnPrimary.QWidget)
	if btnSecondary != nil {
		btnLayout.AddWidget(btnSecondary.QWidget)
	}
	btnLayout.AddWidget(btnUninstall.QWidget)
	btnLayout.AddStretch()

	cardLayout.AddWidget(btnRow)
	parentLayout.AddWidget(group.QWidget)
}
