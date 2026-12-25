package gui

import (
	"jdaw-capsule/backend"

	"github.com/mappu/miqt/qt"
)

func CreateTabLogs(env *backend.Environment, statusBar *qt.QStatusBar) *qt.QWidget {
	widget := qt.NewQWidget(nil)
	layout := qt.NewQVBoxLayout(widget)
	layout.SetContentsMargins(16, 16, 16, 16)
	layout.SetSpacing(10)

	headerRow := qt.NewQWidget(widget)
	headerLayout := qt.NewQHBoxLayout(headerRow)
	headerLayout.SetContentsMargins(0, 0, 0, 0)
	headerLayout.SetSpacing(8)

	titleLabel := qt.NewQLabel(headerRow)
	titleLabel.SetText("JDAW Runtime & Installer Logs (select text or click Copy Logs):")

	btnCopy := qt.NewQPushButton(headerRow)
	btnCopy.SetText("Copy Logs")

	btnClear := qt.NewQPushButton(headerRow)
	btnClear.SetText("Clear Logs")

	headerLayout.AddWidget2(titleLabel.QWidget, 1)
	headerLayout.AddWidget(btnCopy.QWidget)
	headerLayout.AddWidget(btnClear.QWidget)
	layout.AddWidget(headerRow)

	logView := qt.NewQPlainTextEdit(widget)
	logView.SetReadOnly(true)
	logFont := qt.NewQFont6("monospace", 9)
	logView.SetFont(logFont)
	layout.AddWidget2(logView.QWidget, 1)

	var lastVersion uint64
	syncLogs := func() {
		if env.Logs == nil {
			return
		}
		v := env.Logs.Version()
		if v == lastVersion {
			return
		}
		text, newV := env.Logs.Snapshot()
		lastVersion = newV
		logView.SetPlainText(text)
		sb := logView.VerticalScrollBar()
		if sb != nil {
			sb.SetValue(sb.Maximum())
		}
	}

	env.Logf("JDAW Capsule initialized (JDAWDir=%s, FlatpakDir=%s)", env.JDAWDir, env.FlatpakDir)
	syncLogs()

	timer := qt.NewQTimer2(widget.QObject)
	timer.OnTimeout(syncLogs)
	timer.Start(300)

	btnCopy.OnClicked(func() {
		cb := qt.QGuiApplication_Clipboard()
		if cb != nil {
			cb.SetText(logView.ToPlainText())
			statusBar.ShowMessage2("Logs copied to clipboard", 3000)
		}
	})

	btnClear.OnClicked(func() {
		if env.Logs != nil {
			env.Logs.Clear()
		}
		lastVersion = 0
		logView.Clear()
		statusBar.ShowMessage2("Logs cleared", 2000)
	})

	return widget
}
