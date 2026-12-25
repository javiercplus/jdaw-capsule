package gui

import (
	"jdaw-capsule/backend"

	"github.com/mappu/miqt/qt"
)

func CreateTabInstallYabridge(env *backend.Environment, statusBar *qt.QStatusBar) *qt.QWidget {
	widget := qt.NewQWidget(nil)
	layout := qt.NewQVBoxLayout(widget)
	layout.SetContentsMargins(24, 24, 24, 24)
	layout.SetSpacing(12)

	infoGroup := qt.NewQGroupBox(widget)
	infoGroup.SetTitle("yabridge Installation")
	infoLayout := qt.NewQVBoxLayout(infoGroup.QWidget)
	infoLayout.SetContentsMargins(12, 16, 12, 12)
	infoLayout.SetSpacing(8)

	descLabel := qt.NewQLabel(infoGroup.QWidget)
	descLabel.SetText("Download and install yabridge v5.1.1.\nyabridge enables using Windows VST2, VST3, and CLAP plugins in Linux DAWs.")
	descLabel.SetWordWrap(true)
	infoLayout.AddWidget(descLabel.QWidget)

	urlLabel := qt.NewQLabel(infoGroup.QWidget)
	urlLabel.SetText("Source: github.com/robbert-vdh/yabridge/releases/download/5.1.1/yabridge-5.1.1.tar.gz")
	urlLabel.SetWordWrap(true)
	urlFont := qt.NewQFont()
	urlFont.SetPointSize(9)
	urlLabel.SetFont(urlFont)
	infoLayout.AddWidget(urlLabel.QWidget)

	pathLabel := qt.NewQLabel(infoGroup.QWidget)
	pathLabel.SetText("Install to: " + env.YabridgeDir)
	pathLabel.SetWordWrap(true)
	pathFont := qt.NewQFont()
	pathFont.SetPointSize(9)
	pathLabel.SetFont(pathFont)
	infoLayout.AddWidget(pathLabel.QWidget)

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
	btnInstall.SetText("Install yabridge")
	btnInstall.SetMinimumHeight(40)
	btnInstall.SetFont(btnFont)

	btnUninstall := qt.NewQPushButton(btnRow)
	btnUninstall.SetText("Uninstall yabridge")
	btnUninstall.SetMinimumHeight(40)
	btnUninstall.SetFont(btnFont)

	if env.IsYabridgeInstalled() {
		statusLabel.SetText("yabridge is installed in this environment.")
		btnUninstall.SetEnabled(true)
	} else {
		statusLabel.SetText("yabridge is not installed.")
		btnUninstall.SetEnabled(false)
	}

	btnInstall.OnClicked(func() {
		runAsyncAction(
			widget,
			"yabridge",
			"Downloading and extracting yabridge...\nThe UI may be unresponsive during this process.",
			"Installing yabridge...",
			statusLabel,
			statusBar,
			[]*qt.QPushButton{btnInstall, btnUninstall},
			func() error { return env.DownloadYabridge(nil) },
			"yabridge installed successfully!",
			func(err error) {
				btnUninstall.SetEnabled(env.IsYabridgeInstalled())
			},
		)
	})

	btnUninstall.OnClicked(func() {
		if !confirmUninstall(widget, "yabridge") {
			return
		}
		runAsyncAction(
			widget,
			"Uninstall yabridge",
			"Removing yabridge files...",
			"Uninstalling yabridge...",
			statusLabel,
			statusBar,
			[]*qt.QPushButton{btnInstall, btnUninstall},
			func() error { return env.UninstallYabridge() },
			"yabridge uninstalled successfully.",
			func(err error) {
				btnUninstall.SetEnabled(env.IsYabridgeInstalled())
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
