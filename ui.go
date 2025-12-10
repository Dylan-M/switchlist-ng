package main

import (
	"flag"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/dylanmyers/switchlist-ng/internal/logger"
)

// startFyneUI creates and runs the Fyne GUI window
func startFyneUI() {
	// Skip GUI display during tests
	if flag.Lookup("test.v") != nil {
		logger.Info("Skipping Fyne UI in test mode")
		return
	}

	fyneApp := app.New()
	w := fyneApp.NewWindow("SwitchList-NG - Native Desktop Application")
	w.Resize(fyne.NewSize(1024, 768))

	// Create main tab container
	layoutsTab := container.NewVBox(
		widget.NewLabel("Layouts Management"),
		widget.NewButton("Create Layout", func() {
			logger.Info("Create Layout clicked")
		}),
		widget.NewButton("Load Layout", func() {
			logger.Info("Load Layout clicked")
		}),
	)

	trainsTab := container.NewVBox(
		widget.NewLabel("Trains Management"),
		widget.NewButton("Create Train", func() {
			logger.Info("Create Train clicked")
		}),
		widget.NewButton("Assign Cars", func() {
			logger.Info("Assign Cars clicked")
		}),
	)

	carsTab := container.NewVBox(
		widget.NewLabel("Cars Management"),
		widget.NewButton("Add Car", func() {
			logger.Info("Add Car clicked")
		}),
		widget.NewButton("View Cars", func() {
			logger.Info("View Cars clicked")
		}),
	)

	industriesTab := container.NewVBox(
		widget.NewLabel("Industries Management"),
		widget.NewButton("Add Industry", func() {
			logger.Info("Add Industry clicked")
		}),
		widget.NewButton("View Industries", func() {
			logger.Info("View Industries clicked")
		}),
	)

	tabs := container.NewAppTabs(
		container.NewTabItem("Layouts", layoutsTab),
		container.NewTabItem("Trains", trainsTab),
		container.NewTabItem("Cars", carsTab),
		container.NewTabItem("Industries", industriesTab),
	)

	content := container.NewVBox(
		widget.NewLabel("SwitchList-NG - Cross-Platform Edition"),
		widget.NewLabel("Native Fyne UI + HTTP API Server"),
		widget.NewRichTextFromMarkdown("Access the web UI at http://localhost:7713 or use the REST API at http://localhost:7713/api/"),
		tabs,
	)

	w.SetContent(content)
	w.ShowAndRun()
}
