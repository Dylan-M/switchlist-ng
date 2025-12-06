// report_generator.go - Report generation service
//
// Generates reports in various formats based on layout data
// Copyright (c) 2025 Dylan Myers
package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dylanmyers/switchlist/internal/models"
)

// ReportGenerator generates reports in various formats
type ReportGenerator struct {
	config models.ReportConfig
}

// NewReportGenerator creates a new report generator
func NewReportGenerator() *ReportGenerator {
	return &ReportGenerator{
		config: models.DefaultReportConfig(),
	}
}

// SetConfig sets the report configuration
func (rg *ReportGenerator) SetConfig(config models.ReportConfig) {
	rg.config = config
}

// GenerateSwitchListText generates a train switch list as text
func (rg *ReportGenerator) GenerateSwitchListText(train *models.Train, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("CONDUCTOR'S WHEEL REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(fmt.Sprintf("Train: %s", train.Name), rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	buf.WriteString("Init Number  Kind  From/To                             Contents\n")
	buf.WriteString(strings.Repeat("-", rg.config.LineLength))
	buf.WriteString("\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("%-12s %-4s %-31s\n", car.Number, car.Type, car.CurrentLocationID))
	}
	return buf.Bytes()
}

// GenerateCarReportText generates a car manifest as text
func (rg *ReportGenerator) GenerateCarReportText(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("CAR REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	buf.WriteString("Reporting Marks  Type  Location               Contents\n")
	buf.WriteString(strings.Repeat("-", rg.config.LineLength))
	buf.WriteString("\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("%-16s %-4s  %-22s\n", car.Number, car.Type, car.CurrentLocationID))
	}
	return buf.Bytes()
}

// GenerateIndustryReportText generates an industry report as text
func (rg *ReportGenerator) GenerateIndustryReportText(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString(rg.centerString("INDUSTRY REPORT", rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(layout.Name, rg.config.LineLength))
	buf.WriteString("\n")
	buf.WriteString(rg.centerString(time.Now().Format("January 2, 2006"), rg.config.LineLength))
	buf.WriteString("\n\n")
	for _, industry := range industries {
		buf.WriteString(fmt.Sprintf("%s: %s\n", industry.Name, industry.Abbr))
		buf.WriteString("  Reporting marks  type   contents\n")
		carCount := 0
		for _, car := range cars {
			if car.CurrentLocationID == industry.PlaceID {
				buf.WriteString(fmt.Sprintf("  %-16s %-4s\n", car.Number, car.Type))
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

// GenerateSwitchListCSV generates a switch list as CSV
func (rg *ReportGenerator) GenerateSwitchListCSV(train *models.Train, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()

	// Write header
	writer.Write([]string{"Car Number", "Type", "Current Location"})

	// Write car data
	for _, car := range cars {
		writer.Write([]string{car.Number, car.Type, car.CurrentLocationID})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateCarReportCSV generates a car report as CSV
func (rg *ReportGenerator) GenerateCarReportCSV(cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()

	writer.Write([]string{"Number", "Type", "Owner", "Home Division", "Current Location"})
	for _, car := range cars {
		writer.Write([]string{car.Number, car.Type, car.Owner, car.HomeDivision, car.CurrentLocationID})
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateIndustryReportCSV generates an industry report as CSV
func (rg *ReportGenerator) GenerateIndustryReportCSV(industries []*models.Industry, cars []*models.Car) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	defer writer.Flush()

	writer.Write([]string{"Industry", "Abbreviation", "Car Number", "Type", "Owner"})
	for _, industry := range industries {
		for _, car := range cars {
			if car.CurrentLocationID == industry.PlaceID {
				writer.Write([]string{industry.Name, industry.Abbr, car.Number, car.Type, car.Owner})
			}
		}
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// GenerateSwitchListJSON generates a switch list as JSON
func (rg *ReportGenerator) GenerateSwitchListJSON(train *models.Train, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "switch_list",
		"generated":   time.Now(),
		"train":       train,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateCarReportJSON generates a car report as JSON
func (rg *ReportGenerator) GenerateCarReportJSON(cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "car_report",
		"generated":   time.Now(),
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateIndustryReportJSON generates an industry report as JSON
func (rg *ReportGenerator) GenerateIndustryReportJSON(industries []*models.Industry, cars []*models.Car) ([]byte, error) {
	data := map[string]interface{}{
		"report_type": "industry_report",
		"generated":   time.Now(),
		"industries":  industries,
		"cars":        cars,
	}
	return json.MarshalIndent(data, "", "  ")
}

// GenerateSwitchListHTML generates a switch list as HTML
func (rg *ReportGenerator) GenerateSwitchListHTML(train *models.Train, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Switch List</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Conductor's Wheel Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>Train: %s - %s</h2>\n", train.Name, time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Car Number</th><th>Type</th><th>Current Location</th></tr>\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td></tr>\n", car.Number, car.Type, car.CurrentLocationID))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

// GenerateCarReportHTML generates a car report as HTML
func (rg *ReportGenerator) GenerateCarReportHTML(layout *models.Layout, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Car Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Car Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	buf.WriteString("<table><tr><th>Number</th><th>Type</th><th>Owner</th><th>Current Location</th></tr>\n")
	for _, car := range cars {
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", car.Number, car.Type, car.Owner, car.CurrentLocationID))
	}
	buf.WriteString("</table>\n</body>\n</html>")
	return buf.Bytes()
}

// GenerateIndustryReportHTML generates an industry report as HTML
func (rg *ReportGenerator) GenerateIndustryReportHTML(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>Industry Report</title>\n")
	buf.WriteString(rg.htmlStyle())
	buf.WriteString("</head>\n<body>\n")
	buf.WriteString("<h1>Industry Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<h2>%s - %s</h2>\n", layout.Name, time.Now().Format("January 2, 2006")))
	for _, industry := range industries {
		buf.WriteString(fmt.Sprintf("<h3>%s (%s)</h3>\n", industry.Name, industry.Abbr))
		buf.WriteString("<table><tr><th>Car Number</th><th>Type</th><th>Owner</th></tr>\n")
		carCount := 0
		for _, car := range cars {
			if car.CurrentLocationID == industry.PlaceID {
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

// GenerateSwitchListPDF generates a switch list as PDF (returns text for now)
func (rg *ReportGenerator) GenerateSwitchListPDF(train *models.Train, cars []*models.Car) ([]byte, error) {
	// For now, return as text with PDF marker
	// In production: use gofpdf library
	text := rg.GenerateSwitchListText(train, cars)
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

// GenerateSwitchListPrintPreview generates a print preview for switch list
func (rg *ReportGenerator) GenerateSwitchListPrintPreview(train *models.Train, cars []*models.Car) []byte {
	return rg.GenerateSwitchListHTML(train, cars)
}

// GenerateCarReportPrintPreview generates a print preview for car report
func (rg *ReportGenerator) GenerateCarReportPrintPreview(layout *models.Layout, cars []*models.Car) []byte {
	return rg.GenerateCarReportHTML(layout, cars)
}

// GenerateIndustryReportPrintPreview generates a print preview for industry report
func (rg *ReportGenerator) GenerateIndustryReportPrintPreview(layout *models.Layout, industries []*models.Industry, cars []*models.Car) []byte {
	return rg.GenerateIndustryReportHTML(layout, industries, cars)
}
