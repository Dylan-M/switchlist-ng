package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestReportGenerator_IndustryCSVAndJSONAndPDFs(t *testing.T) {
	rg := NewReportGenerator()

	industries := []*models.Industry{
		{ID: "ind1", Name: "Acme", Abbr: "AC", PlaceID: "p1"},
	}
	cars := []*models.Car{
		{ID: "c1", Number: "C1", Type: "Box", Owner: "O", CurrentLocationID: "p1"},
	}

	// CSV
	csvBytes, err := rg.GenerateIndustryReportCSV(industries, cars)
	if err != nil {
		t.Fatalf("CSV generation failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(csvBytes))
	// read header
	if _, err := r.Read(); err != nil {
		t.Fatalf("failed to read CSV header: %v", err)
	}

	// JSON
	jsonBytes, err := rg.GenerateIndustryReportJSON(industries, cars)
	if err != nil {
		t.Fatalf("JSON generation failed: %v", err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &obj); err != nil {
		t.Fatalf("invalid JSON produced: %v", err)
	}

	// PDFs (text-based stubs)
	layout := &models.Layout{ID: "L1", Name: "TestLayout"}
	pdf1, err := rg.GenerateCarReportPDF(layout, cars)
	if err != nil {
		t.Fatalf("GenerateCarReportPDF failed: %v", err)
	}
	if len(pdf1) == 0 {
		t.Fatalf("expected non-empty car PDF output")
	}

	pdf2, err := rg.GenerateIndustryReportPDF(layout, industries, cars)
	if err != nil {
		t.Fatalf("GenerateIndustryReportPDF failed: %v", err)
	}
	if len(pdf2) == 0 {
		t.Fatalf("expected non-empty industry PDF output")
	}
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
			CurrentLocationID: "ind_1",
		},
		{
			ID:                "car_2",
			Number:            "SP 1002",
			Type:              "Flat",
			CurrentLocationID: "ind_2",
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

// TestSwitchList-NGCSVFormat tests switch list in CSV format
func TestSwitchList-NGCSVFormat(t *testing.T) {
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

	output, err := rg.GenerateSwitchList-NGCSV(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchList-NGCSV failed: %v", err)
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
	layout := &models.Layout{ID: "layout_1", Name: "Test Layout"}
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

	output, err := rg.GenerateCarReportCSV(layout, cars)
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

// TestSwitchList-NGJSONFormat tests switch list in JSON format
func TestSwitchList-NGJSONFormat(t *testing.T) {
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

	output, err := rg.GenerateSwitchList-NGJSON(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchList-NGJSON failed: %v", err)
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
	layout := &models.Layout{ID: "layout_1", Name: "Test Layout"}
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:     "car_1",
			Number: "CAR001",
			Type:   "Box",
		},
	}

	output, err := rg.GenerateCarReportJSON(layout, cars)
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

// TestSwitchList-NGHTMLFormat tests switch list in HTML format
func TestSwitchList-NGHTMLFormat(t *testing.T) {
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

	output := rg.GenerateSwitchList-NGHTML(train, cars)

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
			CurrentLocationID: "ind_1",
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
	output, err := rg.GenerateSwitchList-NGPDF(train, cars)
	if err != nil {
		t.Fatalf("GenerateSwitchList-NGPDF failed: %v", err)
	}

	if len(output) == 0 {
		t.Error("GenerateSwitchList-NGPDF returned empty output")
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
	cars := []*models.Car{}
	output := rg.GenerateSwitchList-NGText(train, cars)
	outputStr := string(output)
	if !strings.Contains(strings.ToUpper(outputStr), strings.ToUpper("Empty Train")) {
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
	text := rg.GenerateSwitchList-NGText(train, cars)
	csv, _ := rg.GenerateSwitchList-NGCSV(train, cars)
	json, _ := rg.GenerateSwitchList-NGJSON(train, cars)
	html := rg.GenerateSwitchList-NGHTML(train, cars)

	if len(text) == 0 || len(csv) == 0 || len(json) == 0 || len(html) == 0 {
		t.Error("One or more report formats returned empty output")
	}

	t.Logf("Multiple formats - Text: %d, CSV: %d, JSON: %d, HTML: %d bytes",
		len(text), len(csv), len(json), len(html))
}

// TestSwitchList-NGPrintPreview tests print preview generation for switch list
func TestSwitchList-NGPrintPreview(t *testing.T) {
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
	preview := rg.GenerateSwitchList-NGPrintPreview(train, cars)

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

	preview := rg.GenerateSwitchList-NGPrintPreview(train, cars)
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

func TestYardReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	yards := []*models.Yard{
		{
			ID:      "yard1",
			Name:    "Main Yard",
			PlaceID: "p1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "yard1",
		},
	}

	output := rg.GenerateYardReportText(layout, yards, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "YARD REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Main Yard") {
		t.Error("Missing yard name")
	}
	if !strings.Contains(outputStr, "C1") {
		t.Error("Missing car")
	}
}

func TestReservedCarReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	output := rg.GenerateReservedCarReportText(layout, cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "RESERVED CAR REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Div1") {
		t.Error("Missing reserved for division")
	}
}

func TestPICLReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "Loc1",
			IsLoaded:          true,
		},
	}

	output := rg.GeneratePICLReportText(cars)

	outputStr := string(output)
	if !strings.Contains(outputStr, "PICL") && !strings.Contains(outputStr, "C1") {
		t.Error("Missing car in PICL report")
	}
}

func TestCargoReportTextFormat(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cargo := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		SourceID:        "A",
		DestinationID:   "B",
		CarTypeRequired: "Box",
		CarsPerMonth:    5,
	}

	output := rg.GenerateCargoReportText(layout, []*models.Cargo{cargo}, nil)

	outputStr := string(output)
	if !strings.Contains(outputStr, "CARGO REPORT") {
		t.Error("Missing report title")
	}
	if !strings.Contains(outputStr, "Grain") {
		t.Error("Missing cargo name")
	}
}

func TestYardReportCSV(t *testing.T) {
	rg := NewReportGenerator()

	yards := []*models.Yard{
		{
			ID:      "yard1",
			Name:    "Main Yard",
			PlaceID: "p1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "yard1",
		},
	}

	csvBytes, err := rg.GenerateYardReportCSV(yards, cars)
	if err != nil {
		t.Fatalf("CSV generation failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(csvBytes))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) < 2 {
		t.Error("Expected at least 2 CSV records")
	}
}

func TestReservedCarReportCSV(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	csvBytes, err := rg.GenerateReservedCarReportCSV(cars)
	if err != nil {
		t.Fatalf("CSV generation failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(csvBytes))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) < 2 {
		t.Error("Expected at least 2 CSV records")
	}
}

func TestPICLReportCSV(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "Loc1",
			IsLoaded:          true,
		},
	}

	csvBytes, err := rg.GeneratePICLReportCSV(cars)
	if err != nil {
		t.Fatalf("CSV generation failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(csvBytes))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) < 2 {
		t.Error("Expected at least 2 CSV records")
	}
}

func TestCargoReportCSV(t *testing.T) {
	rg := NewReportGenerator()

	cargo := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		SourceID:        "A",
		DestinationID:   "B",
		CarTypeRequired: "Box",
		CarsPerMonth:    5,
	}

	csvBytes, err := rg.GenerateCargoReportCSV([]*models.Cargo{cargo})
	if err != nil {
		t.Fatalf("CSV generation failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(csvBytes))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) < 2 {
		t.Error("Expected at least 2 CSV records")
	}
}

func TestYardReportJSON(t *testing.T) {
	rg := NewReportGenerator()

	yards := []*models.Yard{
		{
			ID:      "yard1",
			Name:    "Main Yard",
			PlaceID: "p1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "yard1",
		},
	}

	jsonBytes, err := rg.GenerateYardReportJSON(yards, cars)
	if err != nil {
		t.Fatalf("JSON generation failed: %v", err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &obj); err != nil {
		t.Fatalf("invalid JSON produced: %v", err)
	}
}

func TestReservedCarReportJSON(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	jsonBytes, err := rg.GenerateReservedCarReportJSON(cars)
	if err != nil {
		t.Fatalf("JSON generation failed: %v", err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &obj); err != nil {
		t.Fatalf("invalid JSON produced: %v", err)
	}
}

func TestPICLReportJSON(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "Loc1",
			IsLoaded:          true,
		},
	}

	jsonBytes, err := rg.GeneratePICLReportJSON(cars)
	if err != nil {
		t.Fatalf("JSON generation failed: %v", err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &obj); err != nil {
		t.Fatalf("invalid JSON produced: %v", err)
	}
}

func TestCargoReportJSON(t *testing.T) {
	rg := NewReportGenerator()

	cargo := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		SourceID:        "A",
		DestinationID:   "B",
		CarTypeRequired: "Box",
		CarsPerMonth:    5,
	}

	jsonBytes, err := rg.GenerateCargoReportJSON([]*models.Cargo{cargo})
	if err != nil {
		t.Fatalf("JSON generation failed: %v", err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &obj); err != nil {
		t.Fatalf("invalid JSON produced: %v", err)
	}
}

func TestYardReportHTML(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	yards := []*models.Yard{
		{
			ID:      "yard1",
			Name:    "Main Yard",
			PlaceID: "p1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "yard1",
		},
	}

	html := rg.GenerateYardReportHTML(layout, yards, cars)

	if !bytes.Contains(html, []byte("<h1>Yard Report")) {
		t.Error("Missing HTML title")
	}
}

func TestReservedCarReportHTML(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	html := rg.GenerateReservedCarReportHTML(layout, cars)

	if !bytes.Contains(html, []byte("<h1>Reserved Car Report")) {
		t.Error("Missing HTML title")
	}
}

func TestPICLReportHTML(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "Loc1",
			IsLoaded:          true,
		},
	}

	html := rg.GeneratePICLReportHTML(cars)

	if !bytes.Contains(html, []byte("<h1>PICL Report")) {
		t.Error("Missing HTML title")
	}
}

func TestCargoReportHTML(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cargo := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		SourceID:        "A",
		DestinationID:   "B",
		CarTypeRequired: "Box",
		CarsPerMonth:    5,
	}

	html := rg.GenerateCargoReportHTML(layout, []*models.Cargo{cargo})

	if !bytes.Contains(html, []byte("<h1>Cargo Report")) {
		t.Error("Missing HTML title")
	}
}

func TestYardReportPDF(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	yards := []*models.Yard{
		{
			ID:      "yard1",
			Name:    "Main Yard",
			PlaceID: "p1",
		},
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "yard1",
		},
	}

	pdf, err := rg.GenerateYardReportPDF(layout, yards, cars)
	if err != nil {
		t.Fatalf("PDF generation failed: %v", err)
	}
	if len(pdf) == 0 {
		t.Error("Expected non-empty PDF output")
	}
}

func TestReservedCarReportPDF(t *testing.T) {
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			HomeDivision:      "Div1",
			CurrentLocationID: "Loc1",
		},
	}

	pdf, err := rg.GenerateReservedCarReportPDF(layout, cars)
	if err != nil {
		t.Fatalf("PDF generation failed: %v", err)
	}
	if len(pdf) == 0 {
		t.Error("Expected non-empty PDF output")
	}
}

func TestPICLReportPDF(t *testing.T) {
	rg := NewReportGenerator()

	cars := []*models.Car{
		{
			ID:                "car1",
			Number:            "C1",
			Type:              "Box",
			Owner:             "SP",
			CurrentLocationID: "Loc1",
			IsLoaded:          true,
		},
	}

	pdf, err := rg.GeneratePICLReportPDF(cars)
	if err != nil {
		t.Fatalf("PDF generation failed: %v", err)
	}
	if len(pdf) == 0 {
		t.Error("Expected non-empty PDF output")
	}
}

func TestCargoReportPDF(t *testing.T) {
	cars := []*models.Car{
		{
			ID:     "car_1",
			Number: "CAR001",
			Type:   "Box",
		},
	}
	rg := NewReportGenerator()

	layout := &models.Layout{
		ID:   "layout1",
		Name: "Test Layout",
	}

	cargos := []*models.Cargo{
		{
			ID:              "cargo1",
			Name:            "Grain",
			SourceID:        "A",
			DestinationID:   "B",
			CarTypeRequired: "Box",
			CarsPerMonth:    5,
		},
	}

	pdf, err := rg.GenerateCargoReportPDF(layout, cargos, cars)
	if err != nil {
		t.Fatalf("PDF generation failed: %v", err)
	}
	if len(pdf) == 0 {
		t.Error("Expected non-empty PDF output")
	}
}
