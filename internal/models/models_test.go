package models

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func roundTripJSON(t *testing.T, v interface{}) interface{} {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("failed to marshal %T: %v", v, err)
	}

	typ := reflect.TypeOf(v)
	ptr := reflect.New(typ)
	if err := json.Unmarshal(data, ptr.Interface()); err != nil {
		t.Fatalf("failed to unmarshal %T: %v", v, err)
	}
	return ptr.Elem().Interface()
}

func TestModelsJSONRoundTrip_All(t *testing.T) {
	now := time.Date(2025, 12, 8, 12, 34, 56, 0, time.UTC)

	industry := Industry{ID: "ind-1", Name: "ACME", Abbr: "ACM"}

	cases := []struct {
		name string
		v    interface{}
	}{
		{"Layout", Layout{ID: "layout-1", Name: "L", Industries: []Industry{industry}}},
		{"Car", Car{ID: "car-a", Number: "123", Type: "box", Owner: "SP", CreatedAt: "2025-02-02"}},
		{"Train", Train{ID: "train-1", Name: "Local", Type: "local", CarIDs: []string{"car-a"}}},
		{"Report", Report{ID: "rep-1", LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchListNG, Content: []byte("x"), CreatedAt: now, UpdatedAt: now}},
		{"CarAssignment", CarAssignment{CarID: "car-a", TrainID: "train-1", DoorNumber: nil, Success: true}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := roundTripJSON(t, c.v)

			wantJSON, err := json.Marshal(c.v)
			if err != nil {
				t.Fatalf("failed to marshal want JSON for %s: %v", c.name, err)
			}
			gotJSON, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("failed to marshal got JSON for %s: %v", c.name, err)
			}
			if !bytes.Equal(wantJSON, gotJSON) {
				t.Fatalf("round-trip JSON mismatch for %s:\nwant=%s\ngot =%s", c.name, string(wantJSON), string(gotJSON))
			}
		})
	}
}

func TestDefaultReportConfigRoundTrip(t *testing.T) {
	cfg := DefaultReportConfig()
	got := roundTripJSON(t, cfg).(ReportConfig)
	if !reflect.DeepEqual(got, cfg) {
		t.Fatalf("DefaultReportConfig round-trip mismatch:\nwant=%#v\ngot =%#v", cfg, got)
	}
}
