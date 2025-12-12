//
// report.go - Report models and types
//
// Based on original SwitchList-NG report patterns by Robert Bowdidge
// Copyright (c) 2025 Dylan Myers <ralgith@gmail.com>
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
// 1. Redistributions of source code must retain the above copyright
//    notice, this list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright
//    notice, this list of conditions and the following disclaimer in the
//    documentation and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
// ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
// OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
// HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
// OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
// SUCH DAMAGE.
//

package models

import "time"

// ReportType represents the type of report to generate
type ReportType string

const (
	// Train-specific reports
	ReportTypeSwitchListNG ReportType = "switchlist-ng" // Traditional switch list
	ReportTypeYardReport   ReportType = "yard_report"   // Yard/industry report
	ReportTypeCarReport    ReportType = "car_report"    // Car manifest
	ReportTypeCargo        ReportType = "cargo"         // Cargo assignments
	ReportTypeIndustry     ReportType = "industry"      // Industry pickup/dropoff

	// Whole-layout reports
	ReportTypeReservedCar ReportType = "reserved_car" // Reserved car report
	ReportTypePICL        ReportType = "picl"         // PICL format (interchange)
)

// ExportFormat represents the output format for reports
type ExportFormat string

const (
	ExportFormatText ExportFormat = "text" // Plain text
	ExportFormatPDF  ExportFormat = "pdf"  // PDF document
	ExportFormatCSV  ExportFormat = "csv"  // CSV spreadsheet
	ExportFormatJSON ExportFormat = "json" // JSON data
	ExportFormatHTML ExportFormat = "html" // HTML document
)

// Report represents a generated report
type Report struct {
	ID          string     `json:"id"`
	LayoutID    string     `json:"layout_id"`
	TrainID     string     `json:"train_id,omitempty"`
	ReportType  ReportType `json:"report_type"`
	Content     []byte     `json:"content,omitempty"`
	ContentText string     `json:"content_text,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ReportOptions contains options for report generation
type ReportOptions struct {
	LayoutID      string       `json:"layout_id"`
	TrainID       string       `json:"train_id,omitempty"`
	ReportType    ReportType   `json:"report_type"`
	ExportFormat  ExportFormat `json:"export_format,omitempty"`
	IncludeHeader bool         `json:"include_header"`
	IncludeFooter bool         `json:"include_footer"`
	TwoColumn     bool         `json:"two_column"` // For text reports
}

// ReportData contains structured data for a report
type ReportData struct {
	LayoutName  string     `json:"layout_name"`
	LayoutDate  time.Time  `json:"layout_date"`
	TrainName   string     `json:"train_name,omitempty"`
	TrainType   string     `json:"train_type,omitempty"`
	ReportType  ReportType `json:"report_type"`
	ReportTitle string     `json:"report_title"`

	// For switch list / train reports
	Cars         []CarDetail `json:"cars,omitempty"`
	Instructions []string    `json:"instructions,omitempty"`

	// For industry reports
	Industries []IndustryDetail `json:"industries,omitempty"`

	// For car / manifest reports
	CarLocations []CarLocation `json:"car_locations,omitempty"`

	// Metadata
	GeneratedAt time.Time `json:"generated_at"`
	PageNumber  int       `json:"page_number,omitempty"`
	TotalPages  int       `json:"total_pages,omitempty"`
}

// CarDetail represents a car entry in a report
type CarDetail struct {
	Number       string `json:"number"`
	Type         string `json:"type"`
	Owner        string `json:"owner,omitempty"`
	LoadType     string `json:"load_type,omitempty"` // Empty/Loaded
	HomeLocation string `json:"home_location,omitempty"`
	CurrentLoc   string `json:"current_location"`
	NextLoc      string `json:"next_location,omitempty"`
	Notes        string `json:"notes,omitempty"`
	Action       string `json:"action,omitempty"` // Drop off/Pick up
}

// IndustryDetail represents an industry entry in a report
type IndustryDetail struct {
	Name     string      `json:"name"`
	Abbr     string      `json:"abbr"`
	Location string      `json:"location"`
	CarTypes []string    `json:"car_types,omitempty"`
	Pickups  []CarDetail `json:"pickups,omitempty"`
	Dropoffs []CarDetail `json:"dropoffs,omitempty"`
}

// CarLocation represents a car's location in a manifest
type CarLocation struct {
	Number          string `json:"number"`
	Type            string `json:"type"`
	Owner           string `json:"owner,omitempty"`
	HomeLocation    string `json:"home_location"`
	CurrentLocation string `json:"current_location"`
	Cargo           string `json:"cargo,omitempty"`
}

// ReportConfig contains configuration for report generation
type ReportConfig struct {
	// Font and formatting
	FontName   string
	FontSize   int
	LineLength int // Characters per line for text reports
	PageWidth  int // Millimeters for PDF
	PageHeight int // Millimeters for PDF

	// Layout
	IncludePageNumbers bool
	IncludeTimestamp   bool
	TwoColumnLayout    bool

	// Content
	IncludeHeader       bool
	IncludeFooter       bool
	IncludeInstructions bool
}

// DefaultReportConfig returns a default report configuration
func DefaultReportConfig() ReportConfig {
	return ReportConfig{
		FontName:            "Courier",
		FontSize:            12,
		LineLength:          80,
		PageWidth:           210,
		PageHeight:          297,
		IncludePageNumbers:  true,
		IncludeTimestamp:    true,
		TwoColumnLayout:     false,
		IncludeHeader:       true,
		IncludeFooter:       true,
		IncludeInstructions: true,
	}
}
