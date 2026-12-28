package fhirparser

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/poetic-systems/patient-demographics-parser/pkg/fhirpatientdemographics"
)

func TestStreamPatientsToMap(t *testing.T) {
	const bundle = `{"resourceType":"Bundle","entry":[
	  {"resource":{"resourceType":"Observation","id":"o1"}},
	  {"resource":{"resourceType":"Patient","name":[{"family":"Doe","given":["Jane"]}],"birthDate":"1990-01-02"}}]}`
	var got []map[string]string
	err := StreamPatients(strings.NewReader(bundle), func(p fhirpatientdemographics.PatientDemographics) error {
		got = append(got, p.ToMap())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["given"] != "Jane" || got[0]["family"] != "Doe" || got[0]["birthDate"] != "1990-01-02" {
		t.Errorf("got %v", got)
	}
}

// TestSyntheaR4 runs every Bundle in the test-data repo's Synthea R4 zip.
// Synthea leaves postalCode off some addresses, so zip is not required.
// Set PATIENT_DEMOGRAPHICS_TEST_DATA to a checkout of
// github.com/poetic-systems/patient-demographics-test-data.
func TestSyntheaR4(t *testing.T) {
	dir := os.Getenv("PATIENT_DEMOGRAPHICS_TEST_DATA")
	if dir == "" {
		t.Skip("PATIENT_DEMOGRAPHICS_TEST_DATA not set")
	}
	zr, err := zip.OpenReader(filepath.Join(dir, "zips", "synthea_sample_data_fhir_r4_nov2021.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	patients := 0
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".json") || strings.Contains(f.Name, "Information") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		err = StreamPatients(rc, func(p fhirpatientdemographics.PatientDemographics) error {
			patients++
			m := p.ToMap()
			for _, k := range []string{"given", "family", "birthDate", "line", "ssnLast4"} {
				if m[k] == "" {
					t.Errorf("%s: no %q in %v", f.Name, k, m)
				}
			}
			return nil
		})
		io.Copy(io.Discard, rc)
		rc.Close()
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
	}
	if patients == 0 {
		t.Fatal("no patients found in the zip")
	}
	t.Logf("%d patients", patients)
}
