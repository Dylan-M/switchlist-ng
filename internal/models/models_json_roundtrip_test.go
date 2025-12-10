package models

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestModelsJSONRoundTrip_Cases(t *testing.T) {
	now := time.Date(2025, 12, 8, 12, 34, 56, 0, time.UTC)
	door := 3

	industry := Industry{
		ID:   "ind-1",
		Name: "ACME Industries",
		Abbr: "ACME",
	}

	cases := []struct {
		name string
		v    interface{}
	}{
		{"Layout", Layout{ID: "layout-1", Name: "L", Industries: []Industry{industry}}},
		{"Car", Car{ID: "car-a", Number: "123", Type: "box", Owner: "SP", CreatedAt: "2025-02-02"}},
		{"Train", Train{ID: "train-1", Name: "Local", Type: "local", CarIDs: []string{"car-a"}}},
		{"Report", Report{ID: "rep-1", LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG, Content: []byte("x"), CreatedAt: now, UpdatedAt: now}},
		{"CarAssignment", CarAssignment{CarID: "car-a", TrainID: "train-1", DoorNumber: &door, Success: true}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, err := json.Marshal(c.v)
			if err != nil {
				t.Fatalf("marshal %s failed: %v", c.name, err)
			}
			// round-trip
			typ := reflect.TypeOf(c.v)
			ptr := reflect.New(typ)
			if err := json.Unmarshal(data, ptr.Interface()); err != nil {
				t.Fatalf("unmarshal %s failed: %v", c.name, err)
			}
			got := ptr.Elem().Interface()

			wantJSON, _ := json.Marshal(c.v)
			gotJSON, _ := json.Marshal(got)
			if !bytes.Equal(wantJSON, gotJSON) {
				t.Fatalf("%s round-trip mismatch\nwant=%s\ngot =%s", c.name, string(wantJSON), string(gotJSON))
			}
		})
	}
}

func TestDefaultReportConfigRoundTrip_Simple(t *testing.T) {
	cfg := DefaultReportConfig()
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal cfg failed: %v", err)
	}
	var got ReportConfig
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal cfg failed: %v", err)
	}
	if !reflect.DeepEqual(got, cfg) {
		t.Fatalf("cfg roundtrip mismatch: got=%#v want=%#v", got, cfg)
	}
}
