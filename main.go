package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("JustADownloadManager")
	w.Resize(fyne.Size{
		Width:  1280,
		Height: 720,
	})
	w.SetContent(widget.NewLabel("Just A Download Manager"))
	w.Show()
	a.Run()
	fmt.Println("Cleaning Up")
}
