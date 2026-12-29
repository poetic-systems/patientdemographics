package ccdaparser

import (
	"testing"

	"github.com/poetic-systems/patient-demographics-parser/pkg/ccdapatientdemographics"
)

func TestClassifyPatientRoleIDsStatePrefix(t *testing.T) {
	cases := []struct {
		name      string
		root      string
		ext       string
		authority string
		want      string // expected formatted extension value, or "" if unprefixed
	}{
		{"AL", "2.16.840.1.113883.4.3.01", "123", "", "US-AL|123"},
		{"AK", "2.16.840.1.113883.4.3.02", "456", "", "US-AK|456"},
		{"DC", "2.16.840.1.113883.4.3.11", "789", "", "US-DC|789"},
		{"WY", "2.16.840.1.113883.4.3.56", "000", "", "US-WY|000"},
		{"URN form", "urn:oid:2.16.840.1.113883.4.3.06", "111", "", "US-CA|111"},
		{"Unknown arc", "2.16.840.1.113883.4.3.99", "222", "", "222"},
		{"Unmapped arc 57", "2.16.840.1.113883.4.3.57", "333", "", "333"},
		{"Single-digit arc", "2.16.840.1.113883.4.3.4", "999", "", "US-AZ|999"},
		// Unknown arc: free-text authority must not be guessed from.
		{"Unknown arc with authority", "2.16.840.1.113883.4.3.99", "222", "California DMV", "222"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ids := []ccdapatientdemographics.ID{{Root: c.root, Extension: c.ext, AssigningAuthorityName: c.authority}}
			var out ccdapatientdemographics.RawPatientData
			classifyPatientRoleIDs(ids, &out)

			if len(out.DriversLicenses) != 1 {
				t.Fatalf("expected 1 driver license, got %d", len(out.DriversLicenses))
			}
			if got := out.DriversLicenses[0].Extension; got != c.want {
				t.Errorf("extension = %q, want %q", got, c.want)
			}
		})
	}
}

// want is an independent copy of the FIPS state-code table, deliberately
// not derived from fipsToState: deriving expectations from the
// implementation's own map would pass even if an entry were wrong.
func TestClassifyPatientRoleIDsAllFIPSStates(t *testing.T) {
	want := []struct{ fips, state string }{
		{"01", "AL"}, {"02", "AK"}, {"04", "AZ"}, {"05", "AR"}, {"06", "CA"},
		{"08", "CO"}, {"09", "CT"}, {"10", "DE"}, {"11", "DC"}, {"12", "FL"},
		{"13", "GA"}, {"15", "HI"}, {"16", "ID"}, {"17", "IL"}, {"18", "IN"},
		{"19", "IA"}, {"20", "KS"}, {"21", "KY"}, {"22", "LA"}, {"23", "ME"},
		{"24", "MD"}, {"25", "MA"}, {"26", "MI"}, {"27", "MN"}, {"28", "MS"},
		{"29", "MO"}, {"30", "MT"}, {"31", "NE"}, {"32", "NV"}, {"33", "NH"},
		{"34", "NJ"}, {"35", "NM"}, {"36", "NY"}, {"37", "NC"}, {"38", "ND"},
		{"39", "OH"}, {"40", "OK"}, {"41", "OR"}, {"42", "PA"}, {"44", "RI"},
		{"45", "SC"}, {"46", "SD"}, {"47", "TN"}, {"48", "TX"}, {"49", "UT"},
		{"50", "VT"}, {"51", "VA"}, {"53", "WA"}, {"54", "WV"}, {"55", "WI"},
		{"56", "WY"},
	}
	if len(want) != 51 {
		t.Fatalf("test table has %d entries, want 51", len(want))
	}
	if len(fipsToState) != len(want) {
		t.Fatalf("fipsToState has %d entries, want %d", len(fipsToState), len(want))
	}
	seen := make(map[string]bool, len(want))
	for _, c := range want {
		if seen[c.fips] {
			t.Fatalf("duplicate FIPS code %q in test table", c.fips)
		}
		seen[c.fips] = true
		t.Run(c.fips+"_"+c.state, func(t *testing.T) {
			ids := []ccdapatientdemographics.ID{{Root: "2.16.840.1.113883.4.3." + c.fips, Extension: "123"}}
			var out ccdapatientdemographics.RawPatientData
			classifyPatientRoleIDs(ids, &out)

			if len(out.DriversLicenses) != 1 {
				t.Fatalf("expected 1 driver license, got %d", len(out.DriversLicenses))
			}
			if got, wantExt := out.DriversLicenses[0].Extension, "US-"+c.state+"|123"; got != wantExt {
				t.Errorf("extension = %q, want %q", got, wantExt)
			}
		})
	}
}

func TestClassifyPatientRoleIDsSSNURNPrefix(t *testing.T) {
	ids := []ccdapatientdemographics.ID{{Root: "urn:oid:2.16.840.1.113883.4.1", Extension: "123-45-6789"}}
	var out ccdapatientdemographics.RawPatientData
	classifyPatientRoleIDs(ids, &out)

	if out.SSN != "123-45-6789" {
		t.Errorf("SSN = %q, want %q", out.SSN, "123-45-6789")
	}
	if out.SSNLast4 != "6789" {
		t.Errorf("SSNLast4 = %q, want %q", out.SSNLast4, "6789")
	}
}

func TestClassifyPatientRoleIDsDoesNotMutateInput(t *testing.T) {
	ids := []ccdapatientdemographics.ID{{Root: "2.16.840.1.113883.4.3.06", Extension: "X"}}
	var out ccdapatientdemographics.RawPatientData
	classifyPatientRoleIDs(ids, &out)

	if got := out.DriversLicenses[0].Extension; got != "US-CA|X" {
		t.Errorf("DriversLicenses[0].Extension = %q, want %q", got, "US-CA|X")
	}
	if got := ids[0].Extension; got != "X" {
		t.Errorf("caller slice mutated: ids[0].Extension = %q, want %q", got, "X")
	}
}
