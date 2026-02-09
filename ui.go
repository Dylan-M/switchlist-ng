package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/Dylan-M/switchlist-ng/internal/logger"
	"github.com/Dylan-M/switchlist-ng/internal/models"
	"github.com/Dylan-M/switchlist-ng/internal/services"
)

// startFyneUI creates and runs the Fyne GUI window
func startFyneUI() {
	// Skip GUI display during tests
	if flag.Lookup("test.v") != nil {
		logger.Info("Skipping Fyne UI in test mode")
		return
	}

	// Skip GUI if no display is available (e.g., in CI environments)
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		logger.Info("Skipping Fyne UI: no display server available (DISPLAY and WAYLAND_DISPLAY not set)")
		// Keep process alive if API or WebUI server is running
		if flag.Lookup("api") != nil || flag.Lookup("webui") != nil {
			select {}
		}
		return
	}

	fyneApp := app.New()
	w := fyneApp.NewWindow("SwitchList-NG")
	w.Resize(fyne.NewSize(1024, 768))

	// header with title and quick actions
	title := widget.NewLabelWithStyle("SwitchList-NG", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	webURL := "http://localhost:7713"
	apiURL := "http://localhost:7713/api/"

	// buttons to open Web UI / API
	webHref, _ := url.Parse(webURL)
	apiHref, _ := url.Parse(apiURL)

	// Check if flags are enabled via CLI
	// Note: webui flag implies api flag (set in main.go), so check both
	webUIEnabled := flag.Lookup("webui") != nil && flag.Lookup("webui").Value.String() == "true"
	apiEnabled := flag.Lookup("api") != nil && flag.Lookup("api").Value.String() == "true"

	webBtn := widget.NewButton("Open Web UI", func() {
		if err := fyneApp.OpenURL(webHref); err != nil {
			dialog.ShowError(fmt.Errorf("failed to open web UI: %w", err), w)
		}
	})
	if !webUIEnabled {
		webBtn.Disable()
	}

	apiBtn := widget.NewButton("Open API Base", func() {
		if err := fyneApp.OpenURL(apiHref); err != nil {
			dialog.ShowError(fmt.Errorf("failed to open API base: %w", err), w)
		}
	})
	if !apiEnabled {
		apiBtn.Disable()
	}

	checkHealthBtn := widget.NewButton("Check Backend", func() {
		// Use the layout service to check DB/backend connectivity
		svc := services.NewLayoutService()
		layouts, err := svc.GetAllLayouts()
		if err != nil {
			dialog.ShowError(fmt.Errorf("backend check failed: %w", err), w)
			return
		}
		dialog.ShowInformation("Backend", fmt.Sprintf("layouts: %d", len(layouts)), w)
	})

	// Create a left sidebar + main content area to mirror the original Mac app layout
	contentArea := container.NewMax() // placeholder that will be swapped

	// Track currently selected layout
	var currentLayout *models.Layout

	// Helper to set the content area
	setContent := func(c fyne.CanvasObject) {
		contentArea.Objects = []fyne.CanvasObject{c}
		contentArea.Refresh()
	}

	// Helper functions to dynamically build panels with data from DB
	buildLayoutsPanel := func() fyne.CanvasObject {
		svc := services.NewLayoutService()
		layouts, err := svc.GetAllLayouts()
		if err != nil {
			return container.NewVBox(
				widget.NewLabelWithStyle("Layouts", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel("Error loading layouts"),
				widget.NewButton("New Layout", func() { openCreateLayoutDialog(w) }),
				widget.NewButton("Import Layout", func() { openImportLayoutDialog(w) }),
			)
		}

		items := []fyne.CanvasObject{
			widget.NewLabelWithStyle("Layouts", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		}

		if len(layouts) == 0 {
			items = append(items, widget.NewLabel("No layouts yet"))
		} else {
			for _, layout := range layouts {
				layoutCopy := layout // capture for closure
				items = append(items,
					container.NewHBox(
						widget.NewLabel(layoutCopy.Name),
						widget.NewButton("Select", func() {
							currentLayout = layoutCopy
							dialog.ShowInformation("Layout", layoutCopy.Name, w)
						}),
					),
				)
			}
		}

		items = append(items,
			widget.NewSeparator(),
			widget.NewButton("New Layout", func() { openCreateLayoutDialog(w) }),
			widget.NewButton("Import Layout", func() { openImportLayoutDialog(w) }),
		)

		return container.NewVBox(items...)
	}

	buildTrainsPanel := func() fyne.CanvasObject {
		layoutSvc := services.NewLayoutService()
		layouts, err := layoutSvc.GetAllLayouts()
		if err != nil {
			return container.NewVBox(
				widget.NewLabelWithStyle("Trains", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel("Error loading trains"),
				widget.NewButton("New Train", func() { openNewTrainDialog(w, currentLayout) }),
				widget.NewButton("Assign Cars", func() { openAssignCarsDialog(w) }),
			)
		}

		headerText := "Trains"
		if currentLayout != nil {
			headerText = fmt.Sprintf("Trains - Layout: %s", currentLayout.Name)
		}

		items := []fyne.CanvasObject{
			widget.NewLabelWithStyle(headerText, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		}

		if len(layouts) == 0 {
			items = append(items, widget.NewLabel("No layouts yet - create a layout first"))
		} else {
			allTrains := []*models.Train{}
			trainSvc := services.NewTrainService()
			for _, layout := range layouts {
				trains, err := trainSvc.GetTrains(layout.ID)
				if err != nil {
					continue
				}
				allTrains = append(allTrains, trains...)
			}

			if len(allTrains) == 0 {
				items = append(items, widget.NewLabel("No trains yet"))
			} else {
				for _, train := range allTrains {
					trainCopy := train // capture for closure
					items = append(items,
						container.NewHBox(
							widget.NewLabel(trainCopy.Name),
							widget.NewButton("Select", func() {
								dialog.ShowInformation("Train", trainCopy.Name, w)
							}),
						),
					)
				}
			}
		}

		items = append(items,
			widget.NewSeparator(),
			widget.NewButton("New Train", func() { openNewTrainDialog(w, currentLayout) }),
			widget.NewButton("Assign Cars", func() { openAssignCarsDialog(w) }),
		)

		return container.NewVBox(items...)
	}

	buildCarsPanel := func() fyne.CanvasObject {
		layoutSvc := services.NewLayoutService()
		layouts, err := layoutSvc.GetAllLayouts()
		if err != nil {
			return container.NewVBox(
				widget.NewLabelWithStyle("Rolling Stock", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel("Error loading cars"),
				widget.NewButton("Add Car", func() { openAddCarDialog(w, currentLayout) }),
				widget.NewButton("View Cars", func() { openViewEntities(w, "/api/cars", "Cars") }),
			)
		}

		headerText := "Rolling Stock"
		if currentLayout != nil {
			headerText = fmt.Sprintf("Rolling Stock - Layout: %s", currentLayout.Name)
		}

		items := []fyne.CanvasObject{
			widget.NewLabelWithStyle(headerText, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		}

		if len(layouts) == 0 {
			items = append(items, widget.NewLabel("No layouts yet - create a layout first"))
		} else {
			allCars := []*models.Car{}
			carSvc := services.NewCarService()
			for _, layout := range layouts {
				cars, err := carSvc.GetCars(layout.ID)
				if err != nil {
					continue
				}
				allCars = append(allCars, cars...)
			}

			if len(allCars) == 0 {
				items = append(items, widget.NewLabel("No cars yet"))
			} else {
				for _, car := range allCars {
					carCopy := car // capture for closure
					items = append(items,
						container.NewHBox(
							widget.NewLabel(carCopy.Number),
							widget.NewButton("Select", func() {
								dialog.ShowInformation("Car", carCopy.Number, w)
							}),
						),
					)
				}
			}
		}

		items = append(items,
			widget.NewSeparator(),
			widget.NewButton("Add Car", func() { openAddCarDialog(w, currentLayout) }),
			widget.NewButton("View Cars", func() { openViewEntities(w, "/api/cars", "Cars") }),
		)

		return container.NewVBox(items...)
	}

	buildIndustriesPanel := func() fyne.CanvasObject {
		layoutSvc := services.NewLayoutService()
		layouts, err := layoutSvc.GetAllLayouts()
		if err != nil {
			return container.NewVBox(
				widget.NewLabelWithStyle("Industries", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel("Error loading industries"),
				widget.NewButton("Add Industry", func() { openAddIndustryDialog(w, currentLayout) }),
				widget.NewButton("View Industries", func() { openViewEntities(w, "/api/industries", "Industries") }),
			)
		}

		headerText := "Industries"
		if currentLayout != nil {
			headerText = fmt.Sprintf("Industries - Layout: %s", currentLayout.Name)
		}

		items := []fyne.CanvasObject{
			widget.NewLabelWithStyle(headerText, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		}

		if len(layouts) == 0 {
			items = append(items, widget.NewLabel("No layouts yet - create a layout first"))
		} else {
			allIndustries := []*models.Industry{}
			industrySvc := services.NewIndustryService()
			for _, layout := range layouts {
				industries, err := industrySvc.GetIndustries(layout.ID)
				if err != nil {
					continue
				}
				allIndustries = append(allIndustries, industries...)
			}

			if len(allIndustries) == 0 {
				items = append(items, widget.NewLabel("No industries yet"))
			} else {
				for _, industry := range allIndustries {
					industryCopy := industry // capture for closure
					items = append(items,
						container.NewHBox(
							widget.NewLabel(industryCopy.Name),
							widget.NewButton("Select", func() {
								dialog.ShowInformation("Industry", industryCopy.Name, w)
							}),
						),
					)
				}
			}
		}

		items = append(items,
			widget.NewSeparator(),
			widget.NewButton("Add Industry", func() { openAddIndustryDialog(w, currentLayout) }),
			widget.NewButton("View Industries", func() { openViewEntities(w, "/api/industries", "Industries") }),
		)

		return container.NewVBox(items...)
	}

	// Default content shown at start
	setContent(container.NewVBox(widget.NewLabel("Welcome to SwitchList-NG")))

	// Sidebar with grouped sections to mimic the Mac layout
	sidebar := container.NewVBox(
		widget.NewLabelWithStyle("SwitchList-NG", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		widget.NewButton("Layouts", func() { setContent(buildLayoutsPanel()) }),
		widget.NewButton("Trains", func() { setContent(buildTrainsPanel()) }),
		widget.NewButton("Cars", func() { setContent(buildCarsPanel()) }),
		widget.NewButton("Industries", func() { setContent(buildIndustriesPanel()) }),
		widget.NewSeparator(),
		container.NewVBox(
			container.NewHBox(webBtn, widget.NewLabel(" "), apiBtn),
			widget.NewLabelWithStyle(
				func() string {
					if !webUIEnabled && !apiEnabled {
						return "💡 Enable Web UI/API with: switchlist-ng --webui\n💡 Enable API only with: switchlist-ng --api"
					} else if !webUIEnabled && apiEnabled {
						return "💡 Enable Web UI with: switchlist-ng --webui"
					}
					return ""
				}(),
				fyne.TextAlignLeading,
				fyne.TextStyle{},
			),
		),
		widget.NewLabel(" "),
		checkHealthBtn,
	)

	// Compose main layout: sidebar at left, content at right
	main := container.NewBorder(nil, nil, sidebar, nil, contentArea)

	// Top header row
	linkRow := container.NewHBox(widget.NewLabel("  "), widget.NewLabel("  "), widget.NewLabel("  "))
	header := container.NewBorder(nil, widget.NewSeparator(), nil, nil, container.NewHBox(title, linkRow))

	content := container.NewVBox(
		header,
		widget.NewSeparator(),
		main,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

// note: UI calls services directly (native mode)

func openCreateLayoutDialog(parent fyne.Window) {
	name := widget.NewEntry()
	name.SetPlaceHolder("Layout name")
	desc := widget.NewMultiLineEntry()
	desc.SetPlaceHolder("Optional description")
	content := container.NewVBox(widget.NewLabel("Create Layout"), name, desc)
	dialog.ShowCustomConfirm("Create Layout", "Create", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowError(fmt.Errorf("layout name is required"), parent)
			return
		}
		pd := dialog.NewProgressInfinite("Creating", "Creating layout...", parent)
		pd.Show()
		go func() {
			defer pd.Hide()
			svc := services.NewLayoutService()
			_, err := svc.CreateLayout(name.Text)
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, parent)
					return
				}
				dialog.ShowInformation("Created", "Layout created.", parent)
			})
		}()
	}, parent)
}

func openImportLayoutDialog(parent fyne.Window) {
	fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		defer r.Close()
		data, _ := io.ReadAll(r)
		im := services.NewImporter()
		exp, err := im.ParseExportData(data)
		if err != nil {
			dialog.ShowError(err, parent)
			return
		}
		// Ask for target layout ID
		layoutEntry := widget.NewEntry()
		layoutEntry.SetPlaceHolder("Target Layout ID")
		conflictOpt := widget.NewSelect([]string{"merge", "skip", "replace"}, func(s string) {})
		conflictOpt.SetSelected("merge")
		content := container.NewVBox(widget.NewLabel("Import options"), layoutEntry, widget.NewLabel("Conflict resolution"), conflictOpt)
		dialog.ShowCustomConfirm("Import Layout", "Import", "Cancel", content, func(ok bool) {
			if !ok {
				return
			}
			opts := services.ImportOptions{TargetLayoutID: layoutEntry.Text}
			switch conflictOpt.Selected {
			case "skip":
				opts.ConflictResolution = services.ConflictSkip
			case "replace":
				opts.ConflictResolution = services.ConflictReplace
			default:
				opts.ConflictResolution = services.ConflictMerge
			}
			// run import
			pd := dialog.NewProgressInfinite("Importing", "Importing layout...", parent)
			pd.Show()
			go func() {
				defer pd.Hide()
				res := im.ImportLayout(exp, opts)
				fyne.Do(func() {
					if !res.Success {
						dialog.ShowError(fmt.Errorf("import errors: %v", res.Errors), parent)
						return
					}
					dialog.ShowInformation("Import", fmt.Sprintf("Imported: trains=%d cars=%d industries=%d", res.TrainsImported, res.CarsImported, res.IndustriesImported), parent)
				})
			}()
		}, parent)
	}, parent)
	fd.Show()
}

func openNewTrainDialog(parent fyne.Window, currentLayout *models.Layout) {
	if currentLayout == nil {
		dialog.ShowError(fmt.Errorf("please select a layout first"), parent)
		return
	}
	name := widget.NewEntry()
	name.SetPlaceHolder("Train name")
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Adding to: %s", currentLayout.Name)),
		widget.NewLabel("Train name:"),
		name,
	)
	dialog.ShowCustomConfirm("New Train", "Create", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowError(fmt.Errorf("train name required"), parent)
			return
		}
		pd := dialog.NewProgressInfinite("Creating", "Creating train...", parent)
		pd.Show()
		go func() {
			defer pd.Hide()
			svc := services.NewTrainService()
			_, err := svc.CreateTrain(currentLayout.ID, name.Text)
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, parent)
					return
				}
				dialog.ShowInformation("Created", "Train created.", parent)
			})
		}()
	}, parent)
}

func openAssignCarsDialog(parent fyne.Window) {
	layoutEntry := widget.NewEntry()
	layoutEntry.SetPlaceHolder("Layout ID to run assignment on (required)")
	respect := widget.NewCheck("Respect siding lengths", func(bool) {})
	assignDoors := widget.NewCheck("Assign doors", func(bool) {})
	content := container.NewVBox(widget.NewLabel("Run car assignment"), layoutEntry, respect, assignDoors)
	dialog.ShowCustomConfirm("Assign Cars", "Run", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if layoutEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("layout id required"), parent)
			return
		}
		pd := dialog.NewProgressInfinite("Assigning", "Running car assignment...", parent)
		pd.Show()
		go func() {
			defer pd.Hide()
			svc := services.NewAssignmentService()
			res, err := svc.AssignCarsToTrains(layoutEntry.Text, respect.Checked, assignDoors.Checked)
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, parent)
					return
				}
				dialog.ShowInformation("Assigned", fmt.Sprintf("assigned=%v, errors=%v", res["assigned_cars"], res["errors"]), parent)
			})
		}()
	}, parent)
}

func openAddCarDialog(parent fyne.Window, currentLayout *models.Layout) {
	if currentLayout == nil {
		dialog.ShowError(fmt.Errorf("please select a layout first"), parent)
		return
	}
	number := widget.NewEntry()
	number.SetPlaceHolder("Road number")
	ctype := widget.NewEntry()
	ctype.SetPlaceHolder("Car type")
	owner := widget.NewEntry()
	owner.SetPlaceHolder("Owner")
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Adding to: %s", currentLayout.Name)),
		widget.NewLabel("Road number:"),
		number,
		widget.NewLabel("Car type:"),
		ctype,
		widget.NewLabel("Owner:"),
		owner,
	)
	dialog.ShowCustomConfirm("Add Car", "Create", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if number.Text == "" {
			dialog.ShowError(fmt.Errorf("car number required"), parent)
			return
		}
		pd := dialog.NewProgressInfinite("Creating", "Creating car...", parent)
		pd.Show()
		go func() {
			defer pd.Hide()
			svc := services.NewCarService()
			_, err := svc.CreateCar(currentLayout.ID, number.Text, ctype.Text, owner.Text, "", "")
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, parent)
					return
				}
				dialog.ShowInformation("Created", "Car created.", parent)
			})
		}()
	}, parent)
}

func openViewEntities(parent fyne.Window, path string, title string) {
	// Ask for layout id
	layoutEntry := widget.NewEntry()
	layoutEntry.SetPlaceHolder("Layout ID to view (required)")
	content := container.NewVBox(widget.NewLabel("View "+title), layoutEntry)
	dialog.ShowCustomConfirm("View Entities", "Load", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if layoutEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("layout id required"), parent)
			return
		}
		var out []byte
		var err error
		switch title {
		case "Cars":
			svc := services.NewCarService()
			cars, e := svc.GetCars(layoutEntry.Text)
			if e != nil {
				err = e
			} else {
				out, _ = json.MarshalIndent(cars, "", "  ")
			}
		case "Industries":
			svc := services.NewIndustryService()
			inds, e := svc.GetIndustries(layoutEntry.Text)
			if e != nil {
				err = e
			} else {
				out, _ = json.MarshalIndent(inds, "", "  ")
			}
		default:
			err = fmt.Errorf("unsupported entity type: %s", title)
		}
		if err != nil {
			dialog.ShowError(err, parent)
			return
		}
		pretty := prettyJSON(out)
		w2 := fyne.CurrentApp().NewWindow(title)
		ta := widget.NewMultiLineEntry()
		ta.SetText(pretty)
		ta.Disable()
		taScroller := container.NewScroll(ta)
		taScroller.SetMinSize(fyne.NewSize(600, 400))
		w2.SetContent(taScroller)
		w2.Show()
	}, parent)
}

// storageExtensionFilter returns a simple FileFilter allowing provided extensions
// no-op: filter omitted to avoid API mismatch across Fyne versions

func openAddIndustryDialog(parent fyne.Window, currentLayout *models.Layout) {
	if currentLayout == nil {
		dialog.ShowError(fmt.Errorf("please select a layout first"), parent)
		return
	}
	name := widget.NewEntry()
	name.SetPlaceHolder("Industry name")
	abbr := widget.NewEntry()
	abbr.SetPlaceHolder("Abbreviation (optional)")
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Adding to: %s", currentLayout.Name)),
		widget.NewLabel("Industry name:"),
		name,
		widget.NewLabel("Abbreviation:"),
		abbr,
	)
	dialog.ShowCustomConfirm("Add Industry", "Create", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowError(fmt.Errorf("industry name required"), parent)
			return
		}
		pd := dialog.NewProgressInfinite("Creating", "Creating industry...", parent)
		pd.Show()
		go func() {
			defer pd.Hide()
			svc := services.NewIndustryService()
			_, err := svc.CreateIndustry(currentLayout.ID, name.Text, abbr.Text)
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, parent)
					return
				}
				dialog.ShowInformation("Created", "Industry created.", parent)
			})
		}()
	}, parent)
}

// prettyJSON will attempt to pretty-print JSON, otherwise return raw string
func prettyJSON(b []byte) string {
	var out bytes.Buffer
	if len(b) == 0 {
		return ""
	}
	trimmed := bytes.TrimSpace(b)
	if bytes.HasPrefix(trimmed, []byte("{")) || bytes.HasPrefix(trimmed, []byte("[")) {
		if err := json.Indent(&out, b, "", "  "); err == nil {
			return out.String()
		}
	}
	return string(b)
}
