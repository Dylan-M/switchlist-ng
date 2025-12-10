//go:build ignore
// +build ignore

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

func TestLayoutJSONRoundTrip(t *testing.T) {
    l := Layout{
        ID:   "layout-1",
        Name: "Test Layout",
        Industries: []Industry{
            {ID: "ind-1", Name: "Mill", Abbr: "MM"},
        },
    }

    b, err := json.Marshal(l)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }

    var l2 Layout
    if err := json.Unmarshal(b, &l2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }

    if l2.ID != l.ID || l2.Name != l.Name || len(l2.Industries) != 1 || l2.Industries[0].ID != "ind-1" {
        t.Fatalf("roundtrip produced unexpected result: %+v", l2)
    }
}

func TestCarJSONRoundTrip(t *testing.T) {
    c := Car{ID: "car-1", Number: "SP 1234", Type: "Box", Owner: "SP", HomeDivision: "SP"}
    b, err := json.Marshal(c)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }
    var c2 Car
    if err := json.Unmarshal(b, &c2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if c2.Number != c.Number || c2.Type != c.Type {
        t.Fatalf("unexpected car after roundtrip: %+v", c2)
    }
}

func TestTrainJSONRoundTrip(t *testing.T) {
    tr := Train{ID: "t-1", Name: "Local", Type: "Local", CarIDs: []string{"car-1", "car-2"}}
    b, err := json.Marshal(tr)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }
    var tr2 Train
    if err := json.Unmarshal(b, &tr2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if len(tr2.CarIDs) != 2 || tr2.CarIDs[0] != "car-1" {
        t.Fatalf("unexpected train after roundtrip: %+v", tr2)
    }
}

func TestJSONRoundTripModels(t *testing.T) {
    now := time.Date(2025, 12, 8, 12, 34, 56, 0, time.UTC)
    door := 3

    industry := Industry{
        ID:            "ind-1",
        Name:          "ACME Industries",
        Abbr:          "ACME",
        PlaceID:       "place-1",
        CarTypes:      []string{"box", "tank"},
        AvailCars:     5,
        HasDoors:      true,
        NumberOfDoors: 2,
        SidingLength:  1000,
        Division:      "west",
        CreatedAt:     "2025-01-01",
        UpdatedAt:     "2025-06-01",
    }

    cases := []struct {
        name string
        v    interface{}
    }{
        {"Train", Train{
            ID: "train-1", Name: "Local 1", Type: "local", CarIDs: []string{"car-a", "car-b"},
            Stops: []string{"place-1", "place-2"}, MaxLength: 1200, CreatedAt: "2025-01-01", UpdatedAt: "2025-06-01",
        }},

        {"Car", Car{
            ID: "car-a", Number: "12345", ReportingMarks: "SP 12345", Type: "box", Owner: "SP",
            HomeDivision: "west", CurrentLocationID: "ind-1", CurrentTrainID: "train-1", CargoID: "cargo-1",
            Length: 50, IsLoaded: true, NextStopID: "ind-2", IntermediateDestID: "yard-1", DaysUntilUnloaded: 3,
            CreatedAt: "2025-02-02", UpdatedAt: "2025-06-02",
        }},

        {"Industry", industry},

        {"Layout", Layout{
            ID: "layout-1", Name: "My Layout", Industries: []Industry{industry}, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
        }},

        {"Place", Place{
            ID: "place-1", Name: "Townsville", Industries: []*Industry{&industry}, Yards: []*Yard{{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500}}, Division: "west", CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
        }},

        {"Yard", Yard{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

        {"Cargo", Cargo{ID: "cargo-1", Name: "Coal", SourceID: "mine-1", DestinationID: "plant-1", CarTypeRequired: "hopper", CarsPerMonth: 10, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

        {"TrainStop", TrainStop{StationID: "place-1", Order: 1}},

        {"CarAssignment", CarAssignment{
            CarID: "car-a", TrainID: "train-1", SourceIndustryID: "ind-1", DestinationIndustryID: "ind-2",
            NextStop: "ind-2", IntermediateDestID: "yard-1", CurrentLocation: "ind-1", DoorNumber: &door, Success: true, Error: "",
        }},

        {"DoorAssignment", DoorAssignment{CarID: "car-a", IndustryID: "ind-1", DoorNumber: 1}},

        {"Report", Report{
            ID: "rep-1", LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG,
            Content: []byte("hello"), ContentText: "hello", CreatedAt: now, UpdatedAt: now,
        }},

        {"ReportOptions", ReportOptions{LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG, ExportFormat: ExportFormatJSON, IncludeHeader: true, IncludeFooter: false, TwoColumn: false}},

        {"ReportData", ReportData{
            LayoutName: "My Layout", LayoutDate: now, TrainName: "Local 1", TrainType: "local", ReportType: ReportTypeSwitchList-NG, ReportTitle: "Test Report",
            Cars:         []CarDetail{{Number: "12345", Type: "box", Owner: "SP", LoadType: "loaded", HomeLocation: "home", CurrentLoc: "ind-1", NextLoc: "ind-2", Notes: "note", Action: "drop"}},
            Instructions: []string{"Do this", "Then that"}, Industries: []IndustryDetail{{Name: "ACME", Abbr: "ACM", Location: "loc-1", CarTypes: []string{"box"}, Pickups: []CarDetail{}, Dropoffs: []CarDetail{}}},
            CarLocations: []CarLocation{{Number: "12345", Type: "box", Owner: "SP", HomeLocation: "home", CurrentLocation: "ind-1", Cargo: "coal"}}, GeneratedAt: now, PageNumber: 1, TotalPages: 1,
        }},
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

func TestLayoutJSONRoundTrip(t *testing.T) {
    l := Layout{
        ID:   "layout-1",
        Name: "Test Layout",
        Industries: []Industry{
            {ID: "ind-1", Name: "Mill", Abbr: "MM"},
        },
    }

    b, err := json.Marshal(l)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }

    var l2 Layout
    if err := json.Unmarshal(b, &l2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }

    if l2.ID != l.ID || l2.Name != l.Name || len(l2.Industries) != 1 || l2.Industries[0].ID != "ind-1" {
        t.Fatalf("roundtrip produced unexpected result: %+v", l2)
    }
}

func TestCarJSONRoundTrip(t *testing.T) {
    c := Car{ID: "car-1", Number: "SP 1234", Type: "Box", Owner: "SP", HomeDivision: "SP"}
    b, err := json.Marshal(c)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }
    var c2 Car
    if err := json.Unmarshal(b, &c2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if c2.Number != c.Number || c2.Type != c.Type {
        t.Fatalf("unexpected car after roundtrip: %+v", c2)
    }
}

func TestTrainJSONRoundTrip(t *testing.T) {
    tr := Train{ID: "t-1", Name: "Local", Type: "Local", CarIDs: []string{"car-1", "car-2"}}
    b, err := json.Marshal(tr)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }
    var tr2 Train
    if err := json.Unmarshal(b, &tr2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if len(tr2.CarIDs) != 2 || tr2.CarIDs[0] != "car-1" {
        t.Fatalf("unexpected train after roundtrip: %+v", tr2)
    }
}

func TestJSONRoundTripModels(t *testing.T) {
    now := time.Date(2025, 12, 8, 12, 34, 56, 0, time.UTC)
    door := 3

    industry := Industry{
        ID:            "ind-1",
        Name:          "ACME Industries",
        Abbr:          "ACME",
        PlaceID:       "place-1",
        CarTypes:      []string{"box", "tank"},
        AvailCars:     5,
        HasDoors:      true,
        NumberOfDoors: 2,
        SidingLength:  1000,
        Division:      "west",
        CreatedAt:     "2025-01-01",
        UpdatedAt:     "2025-06-01",
    }

    cases := []struct {
        name string
        v    interface{}
    }{
        {"Train", Train{
            ID: "train-1", Name: "Local 1", Type: "local", CarIDs: []string{"car-a", "car-b"},
            Stops: []string{"place-1", "place-2"}, MaxLength: 1200, CreatedAt: "2025-01-01", UpdatedAt: "2025-06-01",
        }},

        {"Car", Car{
            ID: "car-a", Number: "12345", ReportingMarks: "SP 12345", Type: "box", Owner: "SP",
            HomeDivision: "west", CurrentLocationID: "ind-1", CurrentTrainID: "train-1", CargoID: "cargo-1",
            Length: 50, IsLoaded: true, NextStopID: "ind-2", IntermediateDestID: "yard-1", DaysUntilUnloaded: 3,
            CreatedAt: "2025-02-02", UpdatedAt: "2025-06-02",
        }},

        {"Industry", industry},

        {"Layout", Layout{
            ID: "layout-1", Name: "My Layout", Industries: []Industry{industry}, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
        }},

        {"Place", Place{
            ID: "place-1", Name: "Townsville", Industries: []*Industry{&industry}, Yards: []*Yard{{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500}}, Division: "west", CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
        }},

        {"Yard", Yard{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

        {"Cargo", Cargo{ID: "cargo-1", Name: "Coal", SourceID: "mine-1", DestinationID: "plant-1", CarTypeRequired: "hopper", CarsPerMonth: 10, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

        {"TrainStop", TrainStop{StationID: "place-1", Order: 1}},

        {"CarAssignment", CarAssignment{
            CarID: "car-a", TrainID: "train-1", SourceIndustryID: "ind-1", DestinationIndustryID: "ind-2",
            NextStop: "ind-2", IntermediateDestID: "yard-1", CurrentLocation: "ind-1", DoorNumber: &door, Success: true, Error: "",
        }},

        {"DoorAssignment", DoorAssignment{CarID: "car-a", IndustryID: "ind-1", DoorNumber: 1}},

        {"Report", Report{
            ID: "rep-1", LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG,
            Content: []byte("hello"), ContentText: "hello", CreatedAt: now, UpdatedAt: now,
        }},

        {"ReportOptions", ReportOptions{LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG, ExportFormat: ExportFormatJSON, IncludeHeader: true, IncludeFooter: false, TwoColumn: false}},

        {"ReportData", ReportData{
            LayoutName: "My Layout", LayoutDate: now, TrainName: "Local 1", TrainType: "local", ReportType: ReportTypeSwitchList-NG, ReportTitle: "Test Report",
            Cars:         []CarDetail{{Number: "12345", Type: "box", Owner: "SP", LoadType: "loaded", HomeLocation: "home", CurrentLoc: "ind-1", NextLoc: "ind-2", Notes: "note", Action: "drop"}},
            Instructions: []string{"Do this", "Then that"}, Industries: []IndustryDetail{{Name: "ACME", Abbr: "ACM", Location: "loc-1", CarTypes: []string{"box"}, Pickups: []CarDetail{}, Dropoffs: []CarDetail{}}},
            CarLocations: []CarLocation{{Number: "12345", Type: "box", Owner: "SP", HomeLocation: "home", CurrentLocation: "ind-1", Cargo: "coal"}}, GeneratedAt: now, PageNumber: 1, TotalPages: 1,
        }},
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
package models

import (
    "encoding/json"
    "testing"
)

func TestLayoutJSONRoundTrip(t *testing.T) {
    l := Layout{
        ID:   "layout-1",
        Name: "Test Layout",
        Industries: []Industry{
            {ID: "ind-1", Name: "Mill", Abbr: "MM"},
        },
    }

    b, err := json.Marshal(l)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }

    var l2 Layout
    if err := json.Unmarshal(b, &l2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }

    if l2.ID != l.ID || l2.Name != l.Name || len(l2.Industries) != 1 || l2.Industries[0].ID != "ind-1" {
        t.Fatalf("roundtrip produced unexpected result: %+v", l2)
    }
}

func TestCarJSONRoundTrip(t *testing.T) {
    c := Car{ID: "car-1", Number: "SP 1234", Type: "Box", Owner: "SP", HomeDivision: "SP"}
    b, err := json.Marshal(c)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }
    var c2 Car
    if err := json.Unmarshal(b, &c2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if c2.Number != c.Number || c2.Type != c.Type {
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

			// Create a new zero value of the same type and unmarshal into it.
			typ := reflect.TypeOf(v)
			ptr := reflect.New(typ)
			if err := json.Unmarshal(data, ptr.Interface()); err != nil {
				t.Fatalf("failed to unmarshal %T: %v", v, err)
			}
			return ptr.Elem().Interface()
		}

		func TestLayoutJSONRoundTrip(t *testing.T) {
			l := Layout{
				ID:   "layout-1",
				Name: "Test Layout",
				Industries: []Industry{
					{ID: "ind-1", Name: "Mill", Abbr: "MM"},
				},
			}

			b, err := json.Marshal(l)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}

			var l2 Layout
			if err := json.Unmarshal(b, &l2); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}

			if l2.ID != l.ID || l2.Name != l.Name || len(l2.Industries) != 1 || l2.Industries[0].ID != "ind-1" {
				t.Fatalf("roundtrip produced unexpected result: %+v", l2)
			}
		}

		func TestCarJSONRoundTrip(t *testing.T) {
			c := Car{ID: "car-1", Number: "SP 1234", Type: "Box", Owner: "SP", HomeDivision: "SP"}
			b, err := json.Marshal(c)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}
			var c2 Car
			if err := json.Unmarshal(b, &c2); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if c2.Number != c.Number || c2.Type != c.Type {
				t.Fatalf("unexpected car after roundtrip: %+v", c2)
			}
		}

		func TestTrainJSONRoundTrip(t *testing.T) {
			tr := Train{ID: "t-1", Name: "Local", Type: "Local", CarIDs: []string{"car-1", "car-2"}}
			b, err := json.Marshal(tr)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}
			var tr2 Train
			if err := json.Unmarshal(b, &tr2); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if len(tr2.CarIDs) != 2 || tr2.CarIDs[0] != "car-1" {
				t.Fatalf("unexpected train after roundtrip: %+v", tr2)
			}
		}

		func TestJSONRoundTripModels(t *testing.T) {
			now := time.Date(2025, 12, 8, 12, 34, 56, 0, time.UTC)
			door := 3

			industry := Industry{
				ID:            "ind-1",
				Name:          "ACME Industries",
				Abbr:          "ACME",
				PlaceID:       "place-1",
				CarTypes:      []string{"box", "tank"},
				AvailCars:     5,
				HasDoors:      true,
				NumberOfDoors: 2,
				SidingLength:  1000,
				Division:      "west",
				CreatedAt:     "2025-01-01",
				UpdatedAt:     "2025-06-01",
			}

			cases := []struct {
				name string
				v    interface{}
			}{
				{"Train", Train{
					ID: "train-1", Name: "Local 1", Type: "local", CarIDs: []string{"car-a", "car-b"},
					Stops: []string{"place-1", "place-2"}, MaxLength: 1200, CreatedAt: "2025-01-01", UpdatedAt: "2025-06-01",
				}},

				{"Car", Car{
					ID: "car-a", Number: "12345", ReportingMarks: "SP 12345", Type: "box", Owner: "SP",
					HomeDivision: "west", CurrentLocationID: "ind-1", CurrentTrainID: "train-1", CargoID: "cargo-1",
					Length: 50, IsLoaded: true, NextStopID: "ind-2", IntermediateDestID: "yard-1", DaysUntilUnloaded: 3,
					CreatedAt: "2025-02-02", UpdatedAt: "2025-06-02",
				}},

				{"Industry", industry},

				{"Layout", Layout{
					ID: "layout-1", Name: "My Layout", Industries: []Industry{industry}, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
				}},

				{"Place", Place{
					ID: "place-1", Name: "Townsville", Industries: []*Industry{&industry}, Yards: []*Yard{{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500}}, Division: "west", CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02",
				}},

				{"Yard", Yard{ID: "yard-1", Name: "Main Yard", PlaceID: "place-1", SidingLength: 1500, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

				{"Cargo", Cargo{ID: "cargo-1", Name: "Coal", SourceID: "mine-1", DestinationID: "plant-1", CarTypeRequired: "hopper", CarsPerMonth: 10, CreatedAt: "2025-01-01", UpdatedAt: "2025-01-02"}},

				{"TrainStop", TrainStop{StationID: "place-1", Order: 1}},

				{"CarAssignment", CarAssignment{
					CarID: "car-a", TrainID: "train-1", SourceIndustryID: "ind-1", DestinationIndustryID: "ind-2",
					NextStop: "ind-2", IntermediateDestID: "yard-1", CurrentLocation: "ind-1", DoorNumber: &door, Success: true, Error: "",
				}},

				{"DoorAssignment", DoorAssignment{CarID: "car-a", IndustryID: "ind-1", DoorNumber: 1}},

				{"Report", Report{
					ID: "rep-1", LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG,
					Content: []byte("hello"), ContentText: "hello", CreatedAt: now, UpdatedAt: now,
				}},

				{"ReportOptions", ReportOptions{LayoutID: "layout-1", TrainID: "train-1", ReportType: ReportTypeSwitchList-NG, ExportFormat: ExportFormatJSON, IncludeHeader: true, IncludeFooter: false, TwoColumn: false}},

				{"ReportData", ReportData{
					LayoutName: "My Layout", LayoutDate: now, TrainName: "Local 1", TrainType: "local", ReportType: ReportTypeSwitchList-NG, ReportTitle: "Test Report",
					Cars:         []CarDetail{{Number: "12345", Type: "box", Owner: "SP", LoadType: "loaded", HomeLocation: "home", CurrentLoc: "ind-1", NextLoc: "ind-2", Notes: "note", Action: "drop"}},
					Instructions: []string{"Do this", "Then that"}, Industries: []IndustryDetail{{Name: "ACME", Abbr: "ACM", Location: "loc-1", CarTypes: []string{"box"}, Pickups: []CarDetail{}, Dropoffs: []CarDetail{}}},
					CarLocations: []CarLocation{{Number: "12345", Type: "box", Owner: "SP", HomeLocation: "home", CurrentLocation: "ind-1", Cargo: "coal"}}, GeneratedAt: now, PageNumber: 1, TotalPages: 1,
				}},
			}

			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					got := roundTripJSON(t, c.v)

					// Compare canonical JSON output rather than Go value equality.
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
