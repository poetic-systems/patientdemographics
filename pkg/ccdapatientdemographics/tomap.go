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
// nickname, family, suffix, birthDate, line, city, region, postal, phone, email and
// ssnLast4. A given with qualifier "CL" (call me) goes under "nickname", not "given".
// The suffix element wins over a trailing suffix token in the last given. Further names, phones
// and emails go under "given.1", "phone.1" and so on, up to MaxKnownNames, legal
// ("L") names first and repeats left out. The i-th address gives "line.i", "city.i",
// "region.i" and "postal.i". A value that is absent is left out of the map.
func (r RawPatientData) ToMap() map[string]string {
	m := map[string]string{}
	var givens, nicknames, families []string
	for _, n := range orderedNames(r.Demographics.Patient.Names) {
		var names []string
		for _, g := range n.Givens {
			if g.Qualifier != "CL" {
				names = append(names, g.Value)
			} else {
				nicknames = append(nicknames, g.Value)
			}
		}
		names, suffix := splitSuffix(names, n.Suffix)
		setFirst(m, "suffix", suffix)
		givens = append(givens, names...)
		families = append(families, n.Family)
	}
	setNumbered(m, "given", givens)
	setNumbered(m, "nickname", nicknames)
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

// suffixes are the generational suffixes recognised in a given name, compared
// whole-token, case-insensitively and without a trailing period.
var suffixes = map[string]bool{"jr": true, "sr": true, "ii": true, "iii": true, "iv": true}

// splitSuffix returns given without a trailing suffix token, and the suffix: the
// dedicated suffix element if there is one, else the token taken from the given.
func splitSuffix(given []string, suffix string) ([]string, string) {
	if strings.TrimSpace(suffix) != "" {
		given, _ = trimSuffix(given)
		return given, suffix
	}
	return trimSuffix(given)
}

// trimSuffix takes a trailing suffix token off the last given.
func trimSuffix(given []string) ([]string, string) {
	if len(given) == 0 {
		return given, ""
	}
	last := given[len(given)-1]
	i := strings.LastIndexAny(last, " \t")
	if i < 0 || strings.TrimSpace(last[:i]) == "" || !suffixes[strings.ToLower(strings.TrimRight(last[i+1:], "."))] {
		return given, ""
	}
	clean := append([]string{}, given...)
	clean[len(clean)-1] = strings.TrimSpace(last[:i])
	return clean, last[i+1:]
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

// setFirst sets key only if it is not already set, so the first value wins.
func setFirst(m map[string]string, key, v string) {
	if _, ok := m[key]; !ok {
		set(m, key, v)
	}
}
