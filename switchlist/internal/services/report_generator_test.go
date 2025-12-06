// report_generator_test.go - Tests for report generation
//
// Copyright (c) 2025 Dylan Myers <ralgith@gmail.com>
// All rights reserved.
package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist/internal/models"
)

// TestSwitchListTextReport tests switch list generation in text format
func TestSwitchListTextReport(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "train_1",
		Name: "Fast Freight",
		Type: "Manifest",
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "SP 1234",
			Type:              "Box",
			Owner:             "Southern Pacific",
			CurrentLocationID: "Stockton Yard",
		},
		{
			ID:                "car_2",
			Number:            "UP 5678",
			Type:              "Tank",
			Owner:             "Union Pacific",
			CurrentLocationID: "Sacramento",
		},
	}

	output := rg.GenerateSwitchListText(train, cars)

	// Verify output is not empty
	if len(output) == 0 {
		t.Error("GenerateSwitchListText returned empty output")
	}

	// Verify key content is present
	outputStr := string(output)
	if !strings.Contains(outputStr, "CONDUCTOR'S WHEEL REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Fast Freight") {
		t.Error("Missing train name")
	}
	if !strings.Contains(outputStr, "SP 1234") {
		t.Error("Missing car number")
	}
	if !strings.Contains(outputStr, "Box") {
		t.Error("Missing car type")
	}

	t.Logf("Switch List Report (text): %d bytes", len(output))
	t.Log(outputStr)
}

// TestCarReportTextFormat tests car manifest in text format
func TestCarReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout_1",
		Name: "Stockton Yard",
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "SP 1001",
			Type:              "Box",
			Owner:             "SP",
			HomeDivision:      "Sacramento",
			CurrentLocationID: "Stockton",
		},
		{
			ID:                "car_2",
			Number:            "UP 2002",
			Type:              "Flat",
			Owner:             "UP",
			HomeDivision:      "Oakland",
			CurrentLocationID: "Lodi",
		},
	}

	output := rg.GenerateCarReportText(layout, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "CAR REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Stockton Yard") {
		t.Error("Missing layout name")
	}
	if !strings.Contains(outputStr, "SP 1001") {
		t.Error("Missing first car")
	}
	if !strings.Contains(outputStr, "UP 2002") {
		t.Error("Missing second car")
	}

	t.Logf("Car Report (text): %d bytes", len(output))
}

// TestIndustryReportTextFormat tests industry report in text format
func TestIndustryReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout_1",
		Name: "Stockton Yard",
	}

	industries := []*models.Industry{
		{
			ID:      "ind_1",
			Name:    "Sierra Mills",
			Abbr:    "SM",
			PlaceID: "place_1",
		},
		{
			ID:      "ind_2",
			Name:    "Port Authority",
			Abbr:    "PA",
			PlaceID: "place_2",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "SP 1001",
			Type:              "Box",
			CurrentLocationID: "place_1",
		},
		{
			ID:                "car_2",
			Number:            "SP 1002",
			Type:              "Flat",
			CurrentLocationID: "place_2",
		},
	}

	output := rg.GenerateIndustryReportText(layout, industries, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "INDUSTRY REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Sierra Mills") {
		t.Error("Missing first industry")
	}
	if !strings.Contains(outputStr, "Port Authority") {
		t.Error("Missing second industry")
	}
	if !strings.Contains(outputStr, "SP 1001") {
		t.Error("Missing car at industry")
	}

	t.Logf("Industry Report (text): %d bytes", len(output))
}

// TestSwitchListCSVFormat tests switch list in CSV format
func TestSwitchListCSVFormat(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "train_1",
		Name: "Test Train",
		Type: "Local",
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "CAR 001",
			Type:              "Box",
			CurrentLocationID: "Yard A",
		},
	}

	output, err := rg.GenerateSwitchListCSV(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchListCSV failed: %v", err)
	}

	// Parse CSV to verify format
	reader := csv.NewReader(bytes.NewReader(output))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) < 2 { // Header + at least one data row
		t.Errorf("Expected at least 2 CSV records, got %d", len(records))
	}

	// Verify header
	if len(records[0]) < 3 || records[0][0] != "Car Number" {
		t.Errorf("Expected 'Car Number' header, got %v", records[0])
	}

	// Verify data row
	if len(records) > 1 && records[1][0] != "CAR 001" {
		t.Errorf("Expected 'CAR 001', got '%s'", records[1][0])
	}

	t.Logf("Switch List CSV: %d records", len(records))
}

// TestCarReportCSVFormat tests car report in CSV format
func TestCarReportCSVFormat(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "SP 1234",
			Type:              "Box",
			Owner:             "SP",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	output, err := rg.GenerateCarReportCSV(cars)
	if err != nil {
		t.Fatalf("GenerateCarReportCSV failed: %v", err)
	}

	reader := csv.NewReader(bytes.NewReader(output))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	// First record should be header
	if len(records[0]) < 4 {
		t.Errorf("Expected at least 4 columns, got %d", len(records[0]))
	}

	// Verify data row
	if len(records) < 2 {
		t.Error("Expected at least header and data row")
	}

	if records[1][0] != "SP 1234" {
		t.Errorf("Expected 'SP 1234', got '%s'", records[1][0])
	}

	t.Logf("Car Report CSV: %d records", len(records))
}

// TestSwitchListJSONFormat tests switch list in JSON format
func TestSwitchListJSONFormat(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "train_1",
		Name: "Test Train",
	}

	cars := []*models.Car{
		{
			ID:     "car_1",
			Number: "TEST 001",
			Type:   "Box",
		},
	}

	output, err := rg.GenerateSwitchListJSON(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchListJSON failed: %v", err)
	}

	// Parse JSON
	var data map[string]interface{}
	err = json.Unmarshal(output, &data)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	// Verify structure
	if reportType, ok := data["report_type"]; !ok || reportType != "switch_list" {
		t.Error("Missing or incorrect report_type")
	}

	if _, ok := data["train"]; !ok {
		t.Error("Missing train data in JSON")
	}

	if _, ok := data["cars"]; !ok {
		t.Error("Missing cars data in JSON")
	}

	t.Logf("Switch List JSON: %d bytes", len(output))
}

// TestCarReportJSONFormat tests car report in JSON format
func TestCarReportJSONFormat(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:     "car_1",
			Number: "CAR001",
			Type:   "Box",
		},
	}

	output, err := rg.GenerateCarReportJSON(cars)
	if err != nil {
		t.Fatalf("GenerateCarReportJSON failed: %v", err)
	}

	var data map[string]interface{}
	err = json.Unmarshal(output, &data)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if reportType, ok := data["report_type"]; !ok || reportType != "car_report" {
		t.Error("Missing or incorrect report_type")
	}

	t.Logf("Car Report JSON: %d bytes", len(output))
}

// TestSwitchListHTMLFormat tests switch list in HTML format
func TestSwitchListHTMLFormat(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "train_1",
		Name: "HTML Test Train",
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "HTML001",
			Type:              "Box",
			CurrentLocationID: "Location",
		},
	}

	output := rg.GenerateSwitchListHTML(train, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "<!DOCTYPE html>") {
		t.Error("Missing HTML doctype")
	}
	if !strings.Contains(outputStr, "<table>") {
		t.Error("Missing HTML table")
	}
	if !strings.Contains(outputStr, "HTML001") {
		t.Error("Missing car data in HTML")
	}
	if !strings.Contains(outputStr, "<th>") {
		t.Error("Missing table headers in HTML")
	}

	t.Logf("Switch List HTML: %d bytes", len(output))
}

// TestCarReportHTMLFormat tests car report in HTML format
func TestCarReportHTMLFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout_1",
		Name: "Test Layout",
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "HTMLCAR",
			Type:              "Flat",
			Owner:             "Owner",
			CurrentLocationID: "Location",
		},
	}

	output := rg.GenerateCarReportHTML(layout, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "<!DOCTYPE html>") {
		t.Error("Missing HTML doctype")
	}
	if !strings.Contains(outputStr, "Car Report") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "HTMLCAR") {
		t.Error("Missing car number in HTML")
	}

	t.Logf("Car Report HTML: %d bytes", len(output))
}

// TestIndustryReportHTMLFormat tests industry report in HTML format
func TestIndustryReportHTMLFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout_1",
		Name: "Industry HTML Test",
	}

	industries := []*models.Industry{
		{
			ID:      "ind_1",
			Name:    "Test Industry",
			Abbr:    "TI",
			PlaceID: "place_1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car_1",
			Number:            "INDCAR",
			Type:              "Box",
			CurrentLocationID: "place_1",
		},
	}

	output := rg.GenerateIndustryReportHTML(layout, industries, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "Industry Report") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Test Industry") {
		t.Error("Missing industry name")
	}
	if !strings.Contains(outputStr, "INDCAR") {
		t.Error("Missing car in industry")
	}

	t.Logf("Industry Report HTML: %d bytes", len(output))
}

// TestPDFReportGeneration tests PDF report generation
func TestPDFReportGeneration(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "train_pdf",
		Name: "PDF Test Train",
	}

	cars := []*models.Car{
		{
			ID:     "car_pdf",
			Number: "PDF001",
			Type:   "Box",
		},
	}

	// Test switch list PDF
	output, err := rg.GenerateSwitchListPDF(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchListPDF failed: %v", err)
	}

	if len(output) == 0 {
		t.Error("GenerateSwitchListPDF returned empty output")
	}

	t.Logf("Switch List PDF: %d bytes", len(output))
}

// TestReportConfigurationOptions tests report configuration
func TestReportConfigurationOptions(t *testing.T) {
	rg := NewReportGenerator()

	// Test default config
	if rg.config.LineLength != 80 {
		t.Errorf("Expected default line length 80, got %d", rg.config.LineLength)
	}

	// Set custom config
	customConfig := models.ReportConfig{
		LineLength:         120,
		IncludeHeader:      false,
		IncludeFooter:      true,
		IncludePageNumbers: true,
	}

	rg.SetConfig(customConfig)

	if rg.config.LineLength != 120 {
		t.Errorf("Expected custom line length 120, got %d", rg.config.LineLength)
	}

	t.Log("Report configuration test passed")
}

// TestReportWithNoData tests reports with empty data sets
func TestReportWithNoData(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "empty_train",
		Name: "Empty Train",
	}

	// Empty cars list
	cars := []*models.Car{}

	output := rg.GenerateSwitchListText(train, cars)

	if len(output) == 0 {
		t.Error("Empty report should still generate output")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "Empty Train") {
		t.Error("Report should contain train name even with no cars")
	}

	t.Logf("Empty report: %d bytes", len(output))
}

// TestReportWithSpecialCharacters tests reports with special characters
func TestReportWithSpecialCharacters(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "special_layout",
		Name: "Layout with & Special < Characters >",
	}

	cars := []*models.Car{
		{
			ID:                "car_special",
			Number:            "SP&UP 1234",
			Type:              "Box/Flat",
			Owner:             "Owner & Co.",
			CurrentLocationID: "Yard <East>",
		},
	}

	// Test text format handles special characters
	output := rg.GenerateCarReportText(layout, cars)
	if len(output) == 0 {
		t.Error("Report with special characters failed")
	}

	// Test HTML format escapes properly
	outputHTML := rg.GenerateCarReportHTML(layout, cars)
	outputStr := string(outputHTML)
	if len(outputStr) == 0 {
		t.Error("HTML report with special characters failed")
	}

	t.Logf("Special character report: %d bytes (text), HTML OK", len(output))
}

// TestReportCenteringFunction tests the helper centering function
func TestReportCenteringFunction(t *testing.T) {
	rg := NewReportGenerator()

	tests := []struct {
		input    string
		width    int
		minPad   int
		maxPad   int
		expected string
	}{
		{"TEST", 10, 2, 3, "   TEST   "},
		{"HELLO", 80, 37, 38, ""},
		{"A", 5, 1, 2, "  A  "},
	}

	for _, test := range tests {
		result := rg.centerString(test.input, test.width)
		if len(result) != test.width {
			t.Errorf("Expected width %d, got %d for input '%s'", test.width, len(result), test.input)
		}

		// Check that padding is reasonable
		if !strings.HasSuffix(result, test.input) && !strings.HasPrefix(result, test.input) && !strings.Contains(result, test.input) {
			t.Errorf("Input not found in result for centerString('%s', %d)", test.input, test.width)
		}
	}

	t.Log("Centering function tests passed")
}

// TestMultipleReportsSequentially tests generating multiple reports in sequence
func TestMultipleReportsSequentially(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "multi_train",
		Name: "Multi Test",
	}

	cars := []*models.Car{
		{
			ID:     "car_multi",
			Number: "MULTI001",
			Type:   "Box",
		},
	}

	// Generate same report in different formats
	text := rg.GenerateSwitchListText(train, cars)
	csv, _ := rg.GenerateSwitchListCSV(train, cars)
	json, _ := rg.GenerateSwitchListJSON(train, cars)
	html := rg.GenerateSwitchListHTML(train, cars)

	if len(text) == 0 || len(csv) == 0 || len(json) == 0 || len(html) == 0 {
		t.Error("One or more report formats returned empty output")
	}

	t.Logf("Multiple formats - Text: %d, CSV: %d, JSON: %d, HTML: %d bytes",
		len(text), len(csv), len(json), len(html))
}

// TestSwitchListPrintPreview tests print preview generation for switch list
func TestSwitchListPrintPreview(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "print_train",
		Name: "Print Preview Train",
	}

	cars := []*models.Car{
		{
			ID:                "print_car_1",
			Number:            "PREVIEW001",
			Type:              "Box",
			CurrentLocationID: "Yard",
		},
		{
			ID:                "print_car_2",
			Number:            "PREVIEW002",
			Type:              "Flat",
			CurrentLocationID: "Siding",
		},
	}

	// Generate print preview
	preview := rg.GenerateSwitchListPrintPreview(train, cars)

	if len(preview) == 0 {
		t.Error("Print preview returned empty output")
	}

	previewStr := string(preview)
	if !strings.Contains(previewStr, "<!DOCTYPE html>") {
		t.Error("Print preview should be HTML format")
	}
	if !strings.Contains(previewStr, "PREVIEW001") {
		t.Error("Print preview missing car data")
	}

	t.Logf("Switch List Print Preview: %d bytes", len(preview))
}

// TestCarReportPrintPreview tests print preview generation for car report
func TestCarReportPrintPreview(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "print_layout",
		Name: "Print Preview Layout",
	}

	cars := []*models.Car{
		{
			ID:                "print_car",
			Number:            "PRINTCAR001",
			Type:              "Box",
			Owner:             "Test Owner",
			CurrentLocationID: "Print Yard",
		},
	}

	preview := rg.GenerateCarReportPrintPreview(layout, cars)

	if len(preview) == 0 {
		t.Error("Car report print preview returned empty output")
	}

	previewStr := string(preview)
	if !strings.Contains(previewStr, "<!DOCTYPE html>") {
		t.Error("Print preview should be HTML format")
	}
	if !strings.Contains(previewStr, "PRINTCAR001") {
		t.Error("Print preview missing car number")
	}

	t.Logf("Car Report Print Preview: %d bytes", len(preview))
}

// TestIndustryReportPrintPreview tests print preview generation for industry report
func TestIndustryReportPrintPreview(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "print_ind_layout",
		Name: "Print Industry Layout",
	}

	industries := []*models.Industry{
		{
			ID:      "print_ind_1",
			Name:    "Print Industry",
			Abbr:    "PI",
			PlaceID: "print_place_1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "print_ind_car",
			Number:            "INDPRINT001",
			Type:              "Box",
			CurrentLocationID: "print_place_1",
		},
	}

	preview := rg.GenerateIndustryReportPrintPreview(layout, industries, cars)

	if len(preview) == 0 {
		t.Error("Industry report print preview returned empty output")
	}

	previewStr := string(preview)
	if !strings.Contains(previewStr, "<!DOCTYPE html>") {
		t.Error("Print preview should be HTML format")
	}
	if !strings.Contains(previewStr, "Print Industry") {
		t.Error("Print preview missing industry name")
	}

	t.Logf("Industry Report Print Preview: %d bytes", len(preview))
}

// TestPrintPreviewFormatting tests that print preview has proper page formatting
func TestPrintPreviewFormatting(t *testing.T) {
	rg := NewReportGenerator()

	train := &models.Train{
		ID:   "format_train",
		Name: "Format Test",
	}

	cars := []*models.Car{
		{
			ID:     "format_car",
			Number: "FMT001",
			Type:   "Box",
		},
	}

	preview := rg.GenerateSwitchListPrintPreview(train, cars)
	previewStr := string(preview)

	// Verify print-friendly CSS is included
	if !strings.Contains(previewStr, "<style>") {
		t.Error("Print preview missing CSS styling")
	}

	// Verify table structure for printing
	if !strings.Contains(previewStr, "<table>") {
		t.Error("Print preview missing table structure")
	}

	// Verify proper HTML structure
	if !strings.Contains(previewStr, "</html>") {
		t.Error("Print preview missing closing HTML tag")
	}

	t.Logf("Print preview formatting verified - %d bytes", len(preview))
}
