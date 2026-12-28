package fhirpatientdemographics

import (
	"fmt"
	"strings"
)

// MaxKnownNames is how many given and family names ToMap emits. It matches the
// patientmatchingorg-3m4p1 rule set's MaxKnownNames.
const MaxKnownNames = 4

// ssnSystem is the FHIR identifier system for a US Social Security Number.
const ssnSystem = "http://hl7.org/fhir/sid/us-ssn"

// ToMap returns the demographics as the raw map[string]string that a poem-core
// rule set takes. Keys are the rule set's: given, family, birthDate, line, zip,
// phone, email and ssnLast4. Further names go under "given.1", "family.1" and so
// on, up to MaxKnownNames, official names first and repeats left out. A value that is absent is left
// out of the map, not set to the empty string.
func (p PatientDemographics) ToMap() map[string]string {
	m := map[string]string{}
	var givens, families []string
	for _, n := range orderedNames(p) {
		givens = append(givens, n.given...)
		if n.family != "" {
			families = append(families, n.family)
		}
	}
	setNumbered(m, "given", givens)
	setNumbered(m, "family", families)
	set(m, "birthDate", p.BirthDate)
	for _, t := range p.Telecom {
		switch t.System {
		case "phone":
			setFirst(m, "phone", t.Value)
		case "email":
			setFirst(m, "email", t.Value)
		}
	}
	if len(p.Address) > 0 {
		a := p.Address[0]
		if len(a.Line) > 0 {
			set(m, "line", a.Line[0])
		}
		set(m, "zip", a.PostalCode)
	}
	for _, id := range p.Identifier {
		if id.System == ssnSystem {
			if d := digits(id.Value); len(d) >= 4 {
				setFirst(m, "ssnLast4", d[len(d)-4:])
			}
		}
	}
	return m
}

type name struct {
	given  []string
	family string
}

// orderedNames lists the given/family pairs with official names first, keeping
// the record's order within each group.
func orderedNames(p PatientDemographics) []name {
	var official, rest []name
	for _, n := range p.Name {
		v := name{given: n.Given, family: n.Family}
		if n.Use == "official" {
			official = append(official, v)
		} else {
			rest = append(rest, v)
		}
	}
	return append(official, rest...)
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
		if i == 0 {
			m[key] = v
		} else {
			m[fmt.Sprintf("%s.%d", key, i)] = v
		}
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

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
