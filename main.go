package main

import (
	"github.com/mappu/miqt/qt"
	"jdaw-capsule/gui"
	"os"
)

func main() {
	app := qt.NewQApplication(os.Args)
	gui.RegisterEmbeddedFonts()
	mainWindow := gui.NewMainWindow(app)
	mainWindow.Show()

	os.Exit(qt.QApplication_Exec())
}
