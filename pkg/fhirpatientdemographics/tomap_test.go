package fhirpatientdemographics

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestToMap(t *testing.T) {
	const patient = `{
	  "resourceType": "Patient",
	  "identifier": [
	    {"system": "http://hospital.example", "value": "12345678"},
	    {"system": "http://hl7.org/fhir/sid/us-ssn", "value": "999-34-2298"}
	  ],
	  "name": [
	    {"use": "maiden", "family": "Smith", "given": ["Jo", "joanne"]},
	    {"use": "official", "family": "Jones", "given": ["Joanne", "Marie"]}
	  ],
	  "telecom": [
	    {"system": "fax", "value": "555-0000"},
	    {"system": "phone", "value": "555-0100"},
	    {"system": "phone", "value": "555-0101"},
	    {"system": "email", "value": "jo@example.com"}
	  ],
	  "birthDate": "1980-02-03",
	  "address": [{"line": ["1 Main St", "Apt 2"], "city": "Boston", "state": "MA", "postalCode": "02134"}]
	}`
	var p PatientDemographics
	if err := json.Unmarshal([]byte(patient), &p); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"given": "Joanne", "given.1": "Marie", "given.2": "Jo",
		"family": "Jones", "family.1": "Smith",
		"birthDate": "1980-02-03",
		"phone":     "555-0100",
		"phone.1":   "555-0101",
		"email":     "jo@example.com",
		"line":      "1 Main St",
		"city":      "Boston",
		"region":    "MA",
		"postal":    "02134",
		"ssnLast4":  "2298",
	}
	if got := p.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("ToMap() =\n%v\nwant\n%v", got, want)
	}
}

func TestToMapOmitsAbsentAndBlank(t *testing.T) {
	var p PatientDemographics
	if got := p.ToMap(); len(got) != 0 {
		t.Errorf("empty patient: ToMap() = %v, want empty", got)
	}
	if err := json.Unmarshal([]byte(`{"name":[{"family":" ","given":["","Al"]}],"address":[{"line":[]}],"identifier":[{"system":"http://hl7.org/fhir/sid/us-ssn","value":"12"}]}`), &p); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"given": "Al"}
	if got := p.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("ToMap() = %v, want %v", got, want)
	}
}

func TestToMapCapsKnownNames(t *testing.T) {
	p := PatientDemographics{Name: []struct {
		Use    string   `json:"use"`
		Family string   `json:"family"`
		Given  []string `json:"given"`
		Suffix []string `json:"suffix"`
	}{{Given: []string{"a", "b", "c", "d", "e", "f"}}}}
	got := p.ToMap()
	if len(got) != MaxKnownNames || got["given.3"] != "d" || got["given.4"] != "" {
		t.Errorf("ToMap() = %v, want %d given keys up to given.3", got, MaxKnownNames)
	}
}

func TestToMapMultipleAddresses(t *testing.T) {
	var p PatientDemographics
	if err := json.Unmarshal([]byte(`{"address": [
	  {"line": ["1 Main St"], "postalCode": "02134"},
	  {"postalCode": "10001"},
	  {"line": ["9 Elm St"]}]}`), &p); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"line": "1 Main St", "postal": "02134",
		"postal.1": "10001", "line.2": "9 Elm St",
	}
	if got := p.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestToMapSuffix(t *testing.T) {
	for _, c := range []struct {
		name, json string
		want       map[string]string
	}{
		{"in given", `{"given": ["John Jr"], "family": "Doe"}`, map[string]string{"given": "John", "family": "Doe", "suffix": "Jr"}},
		{"period and case", `{"given": ["Al", "Bo III."]}`, map[string]string{"given": "Al", "given.1": "Bo", "suffix": "III."}},
		{"element wins", `{"given": ["John Sr"], "suffix": ["III"]}`, map[string]string{"given": "John", "suffix": "III"}},
		{"element only", `{"given": ["John"], "suffix": ["Jr"]}`, map[string]string{"given": "John", "suffix": "Jr"}},
		{"not a whole token", `{"given": ["Bill", "Ira", "Trevor"]}`, map[string]string{"given": "Bill", "given.1": "Ira", "given.2": "Trevor"}},
		{"suffix alone is a given", `{"given": ["Jr"]}`, map[string]string{"given": "Jr"}},
	} {
		var p PatientDemographics
		if err := json.Unmarshal([]byte(`{"name": [`+c.json+`]}`), &p); err != nil {
			t.Fatal(err)
		}
		if got := p.ToMap(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: ToMap() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestToMapNickname(t *testing.T) {
	var p PatientDemographics
	if err := json.Unmarshal([]byte(`{"name": [
	  {"use": "nickname", "given": ["Bill"]},
	  {"use": "official", "family": "Smith", "given": ["William", "James"]}]}`), &p); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"given": "William", "given.1": "James", "nickname": "Bill", "family": "Smith"}
	if got := p.ToMap(); !reflect.DeepEqual(got, want) {
		t.Errorf("ToMap() = %v, want %v", got, want)
	}
}
