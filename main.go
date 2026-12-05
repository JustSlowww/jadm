package main

import (
	"fmt"
	"jadm/DownloadManager"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	dm := DownloadManager.DownloadManager{}
	err := dm.InitFiles()
	if err != nil {
		log.Printf(err.Error())
		return
	}
	a := app.NewWithID("com.JustSlow.JustADownloadManager")
	w := a.NewWindow("JustADownloadManager")
	w.Resize(fyne.Size{
		Width:  1280,
		Height: 720,
	})
	fileMenu := fyne.NewMenu("File", fyne.NewMenuItem("New", nil))
	editMenu := fyne.NewMenu("Settings", fyne.NewMenuItem("Settings", nil))
	helpMenu := fyne.NewMenu("Help", fyne.NewMenuItem("About", func() {
		abt := a.NewWindow("Information About Jadm")
		abt.SetContent(widget.NewLabel("JustADownloadManager v0.1 Built by JustSlow"))
		abt.Show()
	}))
	mainMenu := fyne.NewMainMenu(fileMenu, editMenu, helpMenu)
	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.ContentAddIcon(), func() {
			formWindow := a.NewWindow("Create A New Download")
			formWindow.Resize(fyne.Size{
				Width:  500,
				Height: 200,
			})
			formWindow.SetContent(widget.NewForm(
				widget.NewFormItem("Name", widget.NewEntry()),
				widget.NewFormItem("Url", widget.NewEntry()),
				widget.NewFormItem("Download Location", widget.NewButton("Select Download Location", func() {
					fd := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
						// path is uri.Path
						return
					}, formWindow)
					fd.Show()
				})),
			))
			formWindow.Show()
		}),
		widget.NewToolbarAction(theme.HomeIcon(), func() {}),
	)
	label := widget.NewTable(
		func() (int, int) {
			return 5, 3
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("test")
		},
		func(id widget.TableCellID, object fyne.CanvasObject) {
			return
		},
	)
	w.SetContent(container.NewBorder(
		toolbar,
		nil,
		nil,
		nil,
		label,
	))
	w.SetMainMenu(mainMenu)
	w.Show()
	a.Run()
	fmt.Println("Cleaning Up")
}
