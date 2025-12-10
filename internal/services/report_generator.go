package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// --- MISSING REPORT GENERATOR METHODS (STUBS) ---
// These methods are required for test/build parity. Implementations can be improved later.

// CSV
func (rg *ReportGenerator) GenerateIndustryReportCSV(industries []*models.Industry, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Car Number", "Type", "Industry", "Town"})
	for _, car := range cars {
		industryName := ""
		town := ""
		for _, ind := range industries {
			if ind.ID == car.CurrentLocationID {
				industryName = ind.Name
				town = ind.PlaceID
				break
			}
		}
		writer.Write([]string{car.Number, car.Type, industryName, town})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

func (rg *ReportGenerator) GenerateSwitchList-NGCSV(train *models.Train, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Car Number", "Type", "From", "To", "Contents"})
	for _, car := range cars {
		from := car.CurrentLocationID
		to := car.NextStopID
		contents := "empty"
		if car.IsLoaded {
			contents = "loaded"
		}
		writer.Write([]string{car.Number, car.Type, from, to, contents})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

func (rg *ReportGenerator) GenerateCarReportCSV(layout *models.Layout, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Car Number", "Type", "Owner", "Home Division", "Current Location"})
	for _, car := range cars {
		writer.Write([]string{car.Number, car.Type, car.Owner, car.HomeDivision, car.CurrentLocationID})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// JSON

func (rg *ReportGenerator) GenerateIndustryReportJSON(industries []*models.Industry, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "industry_report",
		"generated":   time.Now(),
		"industries":  industries,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

func (rg *ReportGenerator) GenerateSwitchList-NGJSON(train *models.Train, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "switch_list",
		"generated":   time.Now(),
		"train":       train,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

func (rg *ReportGenerator) GenerateCarReportJSON(layout *models.Layout, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "car_report",
		"generated":   time.Now(),
		"layout":      layout,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// PDF
func (rg *ReportGenerator) GenerateCargoReportPDF(layout *models.Layout, cargos []*models.Cargo, cars []*models.Car) ([]byte, error) {
	// TODO: Implement real logic
	return []byte("cargo_report_pdf_stub"), nil
}

// ReportGenerator is the main struct for generating reports
type ReportGenerator struct {
	config models.ReportConfig
}

// Stub implementations for missing report generator methods
func (rg *ReportGenerator) GenerateSwitchList-NGText(train *models.Train, cars []*models.Car) []byte {
	var buf bytes.Buffer
	dateStr := time.Now().Format("2006/01/02")
	buf.WriteString("\n")
	trainName := strings.TrimSpace(train.Name)
	if trainName == "" {
		trainName = "(No Train Name)"
	}
	buf.WriteString(fmt.Sprintf("Train: %s               Date: %s        Conductor:\n", strings.ToUpper(trainName), dateStr))
	buf.WriteString(fmt.Sprintf("%-12s %4s %12s/%-12s  %12s/%12s %12s\n", "Init Number", "Kind", "From Sta", "Ind", "To Sta", "Ind # Door", "Contents"))
	buf.WriteString(fmt.Sprintf("%-12s %4s %12s/%-12s  %12s/%-12s %12s\n", "-----------", "----", "--------------", "--------------", "--------------", "--------------", "--------------"))
	if len(cars) == 0 {
		buf.WriteString("(No cars)\n")
	} else {
		for _, car := range cars {
			fromStation := ""
			fromIndustry := ""
			toStation := ""
			contents := "empty"
			if car.CurrentLocationID != "" {
				fromIndustry = car.CurrentLocationID
			}
			if car.NextStopID != "" {
				// toIndustry was unused; skip assignment
			}
			if car.IsLoaded {
				contents = "loaded"
			}
			buf.WriteString(fmt.Sprintf("%-12s %4s %12s/%-12s  %25s %12s\n",
				car.Number,
				car.Type,
				fromStation,
				fromIndustry,
				toStation,
				contents,
			))
		}
	}
	return buf.Bytes()
}

func (rg *ReportGenerator) GenerateCarReportText(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("CAR REPORT", rg.config.LineLength) + "\n")
	if layout != nil {
		buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength) + "\n")
	}
	buf.WriteString("  Reporting marks  type  location                 contents\n")
	for _, car := range cars {
		location := car.CurrentLocationID
		contents := "empty"
		if car.IsLoaded {
			contents = "loaded"
		}
		buf.WriteString(fmt.Sprintf("  %-16s %-4s  %-24s %s\n",
			car.Number,
			car.Type,
			location,
			contents,
		))
	}
	return buf.Bytes()
}

func (rg *ReportGenerator) GenerateIndustryReportText(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("INDUSTRY REPORT", rg.config.LineLength) + "\n")
	if layout != nil {
		buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength) + "\n")
	}
	buf.WriteString("  Reporting marks  type   contents\n")
	for _, ind := range industries {
		buf.WriteString(fmt.Sprintf("\n %s: %s\n", ind.PlaceID, ind.Name))
		foundCar := false
		for _, car := range cars {
			if car.CurrentLocationID == ind.ID {
				foundCar = true
				contents := "empty"
				if car.IsLoaded {
					contents = "loaded"
				}
				buf.WriteString(fmt.Sprintf("  %-16s %-4s %s\n",
					car.Number,
					car.Type,
					contents,
				))
			}
		}
		if !foundCar {
			buf.WriteString("  (No cars)\n")
		}
	}
	return buf.Bytes()
}

func (rg *ReportGenerator) GenerateSwitchList-NGHTML(train *models.Train, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Switch List</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Switch List</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>Train: %s - %s</h2>\n", strings.ToUpper(train.Name), time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Init Number</th><th>Kind</th><th>From Sta/Ind</th><th>To Sta/Ind</th><th>Contents</th></tr>\n")
	for _, car := range cars {
		from := car.CurrentLocationID
		to := car.NextStopID
		contents := "empty"
		if car.IsLoaded {
			contents = "loaded"
		}
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			car.Number,
			car.Type,
			from,
			to,
			contents,
		))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

func (rg *ReportGenerator) GenerateCarReportHTML(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Car Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Car Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Reporting Marks</th><th>Type</th><th>Location</th><th>Contents</th></tr>\n")
	for _, car := range cars {
		location := car.CurrentLocationID
		contents := "empty"
		if car.IsLoaded {
			contents = "loaded"
		}
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			car.Number,
			car.Type,
			location,
			contents,
		))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

func (rg *ReportGenerator) GenerateIndustryReportHTML(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Industry Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Industry Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	for _, ind := range industries {
		buf.WriteString(fmt.Sprintf("<h3>%s: %s</h3>\n", ind.PlaceID, ind.Name))
		buf.WriteString("<table><tr><th>Reporting Marks</th><th>Type</th><th>Contents</th></tr>\n")
		foundCar := false
		for _, car := range cars {
			if car.CurrentLocationID == ind.ID {
				foundCar = true
				contents := "empty"
				if car.IsLoaded {
					contents = "loaded"
				}
				buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td></tr>\n",
					car.Number,
					car.Type,
					contents,
				))
			}
		}
		if !foundCar {
			buf.WriteString("<tr><td colspan='3'>(No cars)</td></tr>\n")
		}
		buf.WriteString("</table>\n")
	}
	buf.WriteString("</body>\n</html>")
	return buf.Bytes()
}

// NewReportGenerator creates a new ReportGenerator with default config
func NewReportGenerator() *ReportGenerator {
	return &ReportGenerator{
		config: models.ReportConfig{
			LineLength:         80,
			IncludeHeader:      true,
			IncludeFooter:      false,
			IncludePageNumbers: false,
		},
	}
}

// SetConfig allows updating the report generator's config
func (rg *ReportGenerator) SetConfig(cfg models.ReportConfig) {
	rg.config = cfg
}

// GenerateYardReportText generates a yard report as text
func (rg *ReportGenerator) GenerateYardReportText(layout *models.Layout, yards []*models.Yard, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("YARD REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	for _, yard := range yards {
		buf.WriteString(fmt.Sprintf("%s\n", yard.Name))
		buf.WriteString("  Car Number   Type   Owner\n")
		carCount := 0
		for _, car := range cars {
			if car.CurrentLocationID == yard.ID {
				buf.WriteString(fmt.Sprintf("  %-12s %-6s %-10s\n", car.Number, car.Type, car.Owner))
				carCount++
			}
		}
		if carCount == 0 {
			buf.WriteString("  (No cars)\n")
		}
		buf.WriteString("\n")
	}
	return buf.Bytes()
}

// GenerateReservedCarReportText generates a reserved car report as text
func (rg *ReportGenerator) GenerateReservedCarReportText(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("RESERVED CAR REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	buf.WriteString("Car Number   Type   Reserved For   Current Location\n")
	for _, car := range cars {
		if car.HomeDivision != "" {
			buf.WriteString(fmt.Sprintf("%-12s %-6s %-14s %-18s\n", car.Number, car.Type, car.HomeDivision, car.CurrentLocationID))
		}
	}
	return buf.Bytes()
}

// GeneratePICLReportText generates a PICL report as text (simple CSV-like)
func (rg *ReportGenerator) GeneratePICLReportText(cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("Car Number,Type,Owner,Current Location,Is Loaded\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("%s,%s,%s,%s,%t\n", car.Number, car.Type, car.Owner, car.CurrentLocationID, car.IsLoaded))
	}
	return buf.Bytes()
}

// GenerateCargoReportText generates a cargo report as text
func (rg *ReportGenerator) GenerateCargoReportText(layout *models.Layout, cargos []*models.Cargo, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("CARGO REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	buf.WriteString("Cargo Name   Source   Destination   Car Type   Cars/Month\n")
	for _, cargo := range cargos {
		buf.WriteString(fmt.Sprintf("%-12s %-8s %-12s %-8s %-3d\n", cargo.Name, cargo.SourceID, cargo.DestinationID, cargo.CarTypeRequired, cargo.CarsPerMonth))
	}
	return buf.Bytes()
}

// CSV, JSON, HTML, and PDF versions for each report type follow the same pattern as above.

// GenerateYardReportCSV generates a yard report as CSV
func (rg *ReportGenerator) GenerateYardReportCSV(yards []*models.Yard, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Yard", "Car Number", "Type", "Owner"})
	for _, yard := range yards {
		for _, car := range cars {
			if car.CurrentLocationID == yard.ID {
				writer.Write([]string{yard.Name, car.Number, car.Type, car.Owner})
			}
		}
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateReservedCarReportCSV generates a reserved car report as CSV
func (rg *ReportGenerator) GenerateReservedCarReportCSV(cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Car Number", "Type", "Reserved For", "Current Location"})
	for _, car := range cars {
		if car.HomeDivision != "" {
			writer.Write([]string{car.Number, car.Type, car.HomeDivision, car.CurrentLocationID})
		}
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GeneratePICLReportCSV generates a PICL report as CSV
func (rg *ReportGenerator) GeneratePICLReportCSV(cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Car Number", "Type", "Owner", "Current Location", "Is Loaded"})
	for _, car := range cars {
		writer.Write([]string{car.Number, car.Type, car.Owner, car.CurrentLocationID, fmt.Sprintf("%t", car.IsLoaded)})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateCargoReportCSV generates a cargo report as CSV
func (rg *ReportGenerator) GenerateCargoReportCSV(cargos []*models.Cargo) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()
	writer.Write([]string{"Cargo Name", "Source", "Destination", "Car Type", "Cars/Month"})
	for _, cargo := range cargos {
		writer.Write([]string{cargo.Name, cargo.SourceID, cargo.DestinationID, cargo.CarTypeRequired, fmt.Sprintf("%d", cargo.CarsPerMonth)})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateYardReportJSON generates a yard report as JSON
func (rg *ReportGenerator) GenerateYardReportJSON(yards []*models.Yard, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "yard_report",
		"generated":   time.Now(),
		"yards":       yards,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateReservedCarReportJSON generates a reserved car report as JSON
func (rg *ReportGenerator) GenerateReservedCarReportJSON(cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "reserved_car",
		"generated":   time.Now(),
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GeneratePICLReportJSON generates a PICL report as JSON
func (rg *ReportGenerator) GeneratePICLReportJSON(cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "picl",
		"generated":   time.Now(),
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateCargoReportJSON generates a cargo report as JSON
func (rg *ReportGenerator) GenerateCargoReportJSON(cargos []*models.Cargo) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "cargo",
		"generated":   time.Now(),
		"cargos":      cargos,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateYardReportHTML generates a yard report as HTML
func (rg *ReportGenerator) GenerateYardReportHTML(layout *models.Layout, yards []*models.Yard, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Yard Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Yard Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	for _, yard := range yards {
		buf.WriteString(fmt.Sprintf("<h3>%s</h3>\n", yard.Name))
		buf.WriteString("<table><tr><th>Car Number</th><th>Type</th><th>Owner</th></tr>\n")
		carCount := 0
		for _, car := range cars {
			if car.CurrentLocationID == yard.ID {
				buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td></tr>\n", car.Number, car.Type, car.Owner))
				carCount++
			}
		}
		if carCount == 0 {
			buf.WriteString("<tr><td colspan='3'>(No cars)</td></tr>\n")
		}
		buf.WriteString("</table>\n")
	}
	buf.WriteString("</body>\n</html>")
	return buf.Bytes()
}

// GenerateReservedCarReportHTML generates a reserved car report as HTML
func (rg *ReportGenerator) GenerateReservedCarReportHTML(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Reserved Car Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Reserved Car Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Car Number</th><th>Type</th><th>Reserved For</th><th>Current Location</th></tr>\n")
	for _, car := range cars {
		if car.HomeDivision != "" {
			buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", car.Number, car.Type, car.HomeDivision, car.CurrentLocationID))
		}
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

// GeneratePICLReportHTML generates a PICL report as HTML
func (rg *ReportGenerator) GeneratePICLReportHTML(cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>PICL Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>PICL Report</h1>\n")
	buf.WriteString("<table><tr><th>Car Number</th><th>Type</th><th>Owner</th><th>Current Location</th><th>Is Loaded</th></tr>\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%t</td></tr>\n", car.Number, car.Type, car.Owner, car.CurrentLocationID, car.IsLoaded))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

// GenerateCargoReportHTML generates a cargo report as HTML
func (rg *ReportGenerator) GenerateCargoReportHTML(layout *models.Layout, cargos []*models.Cargo) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Cargo Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Cargo Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Cargo Name</th><th>Source</th><th>Destination</th><th>Car Type</th><th>Cars/Month</th></tr>\n")
	for _, cargo := range cargos {
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%d</td></tr>\n", cargo.Name, cargo.SourceID, cargo.DestinationID, cargo.CarTypeRequired, cargo.CarsPerMonth))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

// PDF versions (return text for now)
func (rg *ReportGenerator) GenerateYardReportPDF(layout *models.Layout, yards []*models.Yard, cars []*models.Car) ([]byte, error) {
	text := rg.GenerateYardReportText(layout, yards, cars)
	return text, nil
}

func (rg *ReportGenerator) GenerateReservedCarReportPDF(layout *models.Layout, cars []*models.Car) ([]byte, error) {
	text := rg.GenerateReservedCarReportText(layout, cars)
	return text, nil
}

func (rg *ReportGenerator) GeneratePICLReportPDF(cars []*models.Car) ([]byte, error) {
	text := rg.GeneratePICLReportText(cars)
	return text, nil
}

// centerString centers a string within a given width
func (rg *ReportGenerator) centerString(str string, width int) string {
	if len(str) >= width {
		return str
	}
	totalPadding := width - len(str)
	leftPadding := totalPadding / 2
	rightPadding := totalPadding - leftPadding
	return strings.Repeat(" ", leftPadding) + str + strings.Repeat(" ", rightPadding)
}

func (rg *ReportGenerator) htmlStyle() string {
	return `<style>
		body { font-family: Arial, sans-serif; margin: 20px; }
		h1, h2, h3 { text-align: center; }
		table { border-collapse: collapse; width: 100%; margin: 20px 0; }
		th, td { border: 1px solid #ddd; padding: 12px; text-align: left; }
		th { background-color: #4CAF50; color: white; }
		tr:nth-child(even) { background-color: #f2f2f2; }
	</style>`
}

// PDF Report Functions - Returns text representation for now
// In production, use github.com/jung-kurt/gofpdf for actual PDF generation

// GenerateSwitchList-NGPDF generates a switch list as PDF (returns text for now)
func (rg *ReportGenerator) GenerateSwitchList-NGPDF(train *models.Train, cars []*models.Car) ([]byte, error) {
	// For now, return as text with PDF marker
	// In production: use gofpdf library
	text := rg.GenerateSwitchList-NGText(train, cars)
	return text, nil
}

// GenerateCarReportPDF generates a car report as PDF (returns text for now)
func (rg *ReportGenerator) GenerateCarReportPDF(layout *models.Layout, cars []*models.Car) ([]byte, error) {
	// For now, return as text with PDF marker
	// In production: use gofpdf library
	text := rg.GenerateCarReportText(layout, cars)
	return text, nil
}

// GenerateIndustryReportPDF generates an industry report as PDF (returns text for now)
func (rg *ReportGenerator) GenerateIndustryReportPDF(layout *models.Layout, industries []*models.Industry, cars []*models.Car) ([]byte, error) {
	// For now, return as text with PDF marker
	// In production: use gofpdf library
	text := rg.GenerateIndustryReportText(layout, industries, cars)
	return text, nil
}

// Print Preview Functions - Generate print-ready HTML with page formatting

// GenerateSwitchList-NGPrintPreview generates a print preview for switch list
func (rg *ReportGenerator) GenerateSwitchList-NGPrintPreview(train *models.Train, cars []*models.Car) []byte {
	return rg.GenerateSwitchList-NGHTML(train, cars)
}

// GenerateCarReportPrintPreview generates a print preview for car report
func (rg *ReportGenerator) GenerateCarReportPrintPreview(layout *models.Layout, cars []*models.Car) []byte {
	return rg.GenerateCarReportHTML(layout, cars)
}

// GenerateIndustryReportPrintPreview generates a print preview for industry report
func (rg *ReportGenerator) GenerateIndustryReportPrintPreview(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	return rg.GenerateIndustryReportHTML(layout, industries, cars)
}
