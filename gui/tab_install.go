package gui

import (
	"jdaw-capsule/backend"

	"github.com/mappu/miqt/qt"
)

func CreateTabInstall(env *backend.Environment, statusBar *qt.QStatusBar) *qt.QWidget {
	widget := qt.NewQWidget(nil)
	layout := qt.NewQVBoxLayout(widget)
	layout.SetContentsMargins(24, 24, 24, 24)
	layout.SetSpacing(12)

	infoGroup := qt.NewQGroupBox(widget)
	infoGroup.SetTitle("Wine Installation")
	infoLayout := qt.NewQVBoxLayout(infoGroup.QWidget)
	infoLayout.SetContentsMargins(12, 16, 12, 12)
	infoLayout.SetSpacing(8)

	descLabel := qt.NewQLabel(infoGroup.QWidget)
	descLabel.SetText("Download and install Wine 7.22 Staging (amd64) for running Windows VST plugins.\nThis will download ~70 MB and extract it to the JDAW data directory.")
	descLabel.SetWordWrap(true)
	infoLayout.AddWidget(descLabel.QWidget)

	pathLabel := qt.NewQLabel(infoGroup.QWidget)
	pathLabel.SetText("Install to: " + env.JDAWDir)
	pathLabel.SetWordWrap(true)
	pathFont := qt.NewQFont()
	pathFont.SetPointSize(9)
	pathLabel.SetFont(pathFont)
	infoLayout.AddWidget(pathLabel.QWidget)

	chkRemovePrefix := qt.NewQCheckBox(infoGroup.QWidget)
	chkRemovePrefix.SetText("Also remove Wine prefix (data/) when uninstalling")
	infoLayout.AddWidget(chkRemovePrefix.QWidget)

	layout.AddWidget(infoGroup.QWidget)

	statusLabel := qt.NewQLabel(widget)
	statusLabel.SetAlignment(qt.AlignCenter)
	statusLabel.SetWordWrap(true)
	layout.AddWidget(statusLabel.QWidget)

	btnRow := qt.NewQWidget(widget)
	btnLayout := qt.NewQHBoxLayout(btnRow)
	btnLayout.SetContentsMargins(0, 0, 0, 0)
	btnLayout.SetSpacing(12)

	btnFont := qt.NewQFont()
	btnFont.SetPointSize(11)

	btnInstall := qt.NewQPushButton(btnRow)
	btnInstall.SetText("Install Wine")
	btnInstall.SetMinimumHeight(40)
	btnInstall.SetFont(btnFont)

	btnUninstall := qt.NewQPushButton(btnRow)
	btnUninstall.SetText("Uninstall Wine")
	btnUninstall.SetMinimumHeight(40)
	btnUninstall.SetFont(btnFont)

	refreshState := func() {
		installed := env.IsWineInstalled()
		btnUninstall.SetEnabled(installed)
		if installed {
			statusLabel.SetText("Wine is installed in this environment.")
		} else {
			statusLabel.SetText("Wine is not installed.")
		}
	}
	refreshState()

	btnInstall.OnClicked(func() {
		runAsyncAction(
			widget,
			"Wine",
			"Downloading and extracting Wine...\nThe UI may be unresponsive during this process.",
			"Installing Wine...",
			statusLabel,
			statusBar,
			[]*qt.QPushButton{btnInstall, btnUninstall},
			func() error { return env.DownloadWine(nil) },
			"Wine installed successfully!",
			func(err error) {
				btnUninstall.SetEnabled(env.IsWineInstalled())
			},
		)
	})

	btnUninstall.OnClicked(func() {
		if !confirmUninstall(widget, "Wine") {
			return
		}
		removePrefix := chkRemovePrefix.IsChecked()
		runAsyncAction(
			widget,
			"Uninstall Wine",
			"Removing Wine files...",
			"Uninstalling Wine...",
			statusLabel,
			statusBar,
			[]*qt.QPushButton{btnInstall, btnUninstall},
			func() error { return env.UninstallWine(removePrefix) },
			"Wine uninstalled successfully.",
			func(err error) {
				btnUninstall.SetEnabled(env.IsWineInstalled())
			},
		)
	})

	btnLayout.AddStretch()
	btnLayout.AddWidget(btnInstall.QWidget)
	btnLayout.AddWidget(btnUninstall.QWidget)
	btnLayout.AddStretch()

	layout.AddWidget(btnRow)
	layout.AddStretch()

	return widget
}
