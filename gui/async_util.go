package gui

import (
	"github.com/mappu/miqt/qt"
)

func runAsyncInstall(parent *qt.QWidget, title string, statusLabel *qt.QLabel, statusBar *qt.QStatusBar, btnInstall *qt.QPushButton, installFunc func() error, successMsg string) {
	runAsyncAction(
		parent,
		title,
		"Downloading and extracting...\nThe UI may be unresponsive during this process.",
		"Installing "+title+"...",
		statusLabel,
		statusBar,
		[]*qt.QPushButton{btnInstall},
		installFunc,
		successMsg,
		nil,
	)
}

func runAsyncAction(
	parent *qt.QWidget,
	title string,
	progressText string,
	statusBarMsg string,
	statusLabel *qt.QLabel,
	statusBar *qt.QStatusBar,
	buttons []*qt.QPushButton,
	actionFunc func() error,
	successMsg string,
	onDone func(err error),
) {
	statusLabel.SetText(progressText)
	for _, b := range buttons {
		if b != nil {
			b.SetEnabled(false)
		}
	}
	statusBar.ShowMessage(statusBarMsg)

	dialog := qt.NewQProgressDialog(parent)
	dialog.SetLabelText(progressText)
	dialog.SetMinimum(0)
	dialog.SetMaximum(0)
	dialog.SetWindowTitle(title)
	dialog.SetCancelButton(nil)
	dialog.Show()

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- actionFunc()
	}()

	var checkTimer *qt.QTimer
	checkTimer = qt.NewQTimer()
	checkTimer.OnTimeout(func() {
		select {
		case err := <-doneCh:
			checkTimer.Stop()
			dialog.Close()
			if err != nil {
				statusLabel.SetText("❌ Error: " + err.Error())
				statusBar.ShowMessage(title + " failed")
			} else {
				statusLabel.SetText("✅ " + successMsg)
				statusBar.ShowMessage2(successMsg, 5000)
			}
			for _, b := range buttons {
				if b != nil {
					b.SetEnabled(true)
				}
			}
			if onDone != nil {
				onDone(err)
			}
		default:
		}
	})
	checkTimer.Start(100)
}

func confirmUninstall(parent *qt.QWidget, name string) bool {
	res := qt.QMessageBox_Question6(
		parent,
		"Uninstall "+name,
		"Are you sure you want to uninstall "+name+" from JDAW?",
		qt.QMessageBox__Yes|qt.QMessageBox__No,
		qt.QMessageBox__No,
	)
	return res == qt.QMessageBox__Yes
}
