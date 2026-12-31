package ccdapatientdemographics

import (
	"fmt"
	"strings"
)

// MaxKnownNames is how many given and family names ToMap emits. It matches the
// patientmatchingorg-3m4p1 rule set's MaxKnownNames.
const MaxKnownNames = 4

// ToMap returns the demographics as the raw map[string]string that a poem-core
// rule set takes, with the same keys as fhirpatientdemographics.ToMap: given,
// family, birthDate, line, city, region, postal, phone, email and ssnLast4. Further names, phones
// and emails go under "given.1", "phone.1" and so on, up to MaxKnownNames, legal
// ("L") names first and repeats left out. The i-th address gives "line.i", "city.i",
// "region.i" and "postal.i". A value that is absent is left out of the map.
func (r RawPatientData) ToMap() map[string]string {
	m := map[string]string{}
	var givens, families []string
	for _, n := range orderedNames(r.Demographics.Patient.Names) {
		givens = append(givens, n.Givens...)
		families = append(families, n.Family)
	}
	setNumbered(m, "given", givens)
	setNumbered(m, "family", families)
	set(m, "birthDate", birthDate(r.Demographics.Patient.BirthTime.Value))
	var phones, emails []string
	for _, t := range r.Demographics.Telecoms {
		switch scheme, v, _ := strings.Cut(t.Value, ":"); strings.ToLower(scheme) {
		case "tel":
			phones = append(phones, v)
		case "mailto":
			emails = append(emails, v)
		}
	}
	setNumbered(m, "phone", phones)
	setNumbered(m, "email", emails)
	for i, a := range r.Demographics.Addresses {
		if i == MaxKnownNames {
			break
		}
		if len(a.StreetLines) > 0 {
			setAt(m, "line", i, a.StreetLines[0])
		}
		setAt(m, "city", i, a.City)
		setAt(m, "region", i, a.State)
		setAt(m, "postal", i, a.PostalCode)
	}
	set(m, "ssnLast4", r.SSNLast4)
	return m
}

// orderedNames lists the names with legal ones first, keeping the record's
// order within each group.
func orderedNames(names []Name) []Name {
	var legal, rest []Name
	for _, n := range names {
		if n.Use == "L" {
			legal = append(legal, n)
		} else {
			rest = append(rest, n)
		}
	}
	return append(legal, rest...)
}

// birthDate turns an HL7 TS value (YYYY, YYYYMM or YYYYMMDD with an optional
// time and zone) into the FHIR date form. A value that is not digits is
// returned as it is, for the rule set's own normalization to reject.
func birthDate(ts string) string {
	ts = strings.TrimSpace(ts)
	d := ts
	if len(d) > 8 {
		d = d[:8]
	}
	for _, c := range d {
		if c < '0' || c > '9' {
			return ts
		}
	}
	switch len(d) {
	case 8:
		return d[:4] + "-" + d[4:6] + "-" + d[6:]
	case 6:
		return d[:4] + "-" + d[4:]
	}
	return d
}

// numberedKey is key for i == 0 and "key.i" after, the rule set's convention for
// names.
func numberedKey(key string, i int) string {
	if i == 0 {
		return key
	}
	return fmt.Sprintf("%s.%d", key, i)
}

func setAt(m map[string]string, key string, i int, v string) {
	set(m, numberedKey(key, i), v)
}

func setNumbered(m map[string]string, key string, vals []string) {
	i := 0
	seen := map[string]bool{}
	for _, v := range vals {
		if v = strings.TrimSpace(v); v == "" || seen[strings.ToLower(v)] {
			continue
		}
		if i == MaxKnownNames {
			return
		}
		seen[strings.ToLower(v)] = true
		m[numberedKey(key, i)] = v
		i++
	}
}

func set(m map[string]string, key, v string) {
	if v = strings.TrimSpace(v); v != "" {
		m[key] = v
	}
}
