package ccdapatientdemographics

import (
	"reflect"
	"testing"
)

func TestToMap(t *testing.T) {
	r := RawPatientData{
		Demographics: PatientRole{
			Addresses: []Address{{StreetLines: []string{"1 Main St", "Apt 2"}, City: "Cambridge", State: "MA", PostalCode: "02139"}},
			Telecoms: []Telecom{
				{Value: "mailto:a@example.org"},
				{Value: "tel:+1(555)555-1212"},
				{Value: "tel:+1(555)555-9999"},
			},
			Patient: Patient{
				Names: []Name{
					{Use: "P", Givens: []string{"Bobby"}, Family: "Smith"},
					{Use: "L", Givens: []string{"Robert", "Q"}, Family: "Smith-Jones"},
				},
				BirthTime: Value{Value: "19800102103000-0500"},
			},
		},
		SSNLast4: "6789",
	}
	want := map[string]string{
		"given": "Robert", "given.1": "Q", "given.2": "Bobby",
		"family": "Smith-Jones", "family.1": "Smith",
		"birthDate": "1980-01-02", "line": "1 Main St", "city": "Cambridge", "region": "MA", "postal": "02139",
		"phone": "+1(555)555-1212", "phone.1": "+1(555)555-9999", "email": "a@example.org", "ssnLast4": "6789",
	}
	if got := r.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestToMapEmpty(t *testing.T) {
	if got := (RawPatientData{}).ToMap(); len(got) != 0 {
		t.Errorf("want empty map, got %v", got)
	}
}

func TestBirthDate(t *testing.T) {
	for in, want := range map[string]string{
		"1980": "1980", "198001": "1980-01", "19800102": "1980-01-02",
		"20010203041500+0100": "2001-02-03", "": "", "unknown": "unknown",
	} {
		if got := birthDate(in); got != want {
			t.Errorf("birthDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestToMapCapsNames(t *testing.T) {
	var ns []Name
	for _, f := range []string{"A", "B", "C", "D", "E"} {
		ns = append(ns, Name{Family: f})
	}
	m := RawPatientData{Demographics: PatientRole{Patient: Patient{Names: ns}}}.ToMap()
	if _, ok := m["family.4"]; ok || m["family.3"] != "D" {
		t.Errorf("want 4 families, got %v", m)
	}
}

func TestToMapMultipleAddresses(t *testing.T) {
	r := RawPatientData{Demographics: PatientRole{Addresses: []Address{
		{StreetLines: []string{"1 Main St"}, PostalCode: "02134"},
		{PostalCode: "10001"},
		{StreetLines: []string{"9 Elm St"}},
	}}}
	want := map[string]string{
		"line": "1 Main St", "postal": "02134",
		"postal.1": "10001", "line.2": "9 Elm St",
	}
	if got := r.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
