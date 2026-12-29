package ccdaparser

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/poetic-systems/patient-demographics-parser/pkg/ccdapatientdemographics"
)

func ExtractPatientAndIdentifiers(r io.Reader) (*ccdapatientdemographics.RawPatientData, error) {
	decoder := xml.NewDecoder(r)
	var result ccdapatientdemographics.RawPatientData
	foundDemographics := false

	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("xml token error: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		// NOTE: the recordTarget, as part of the header information, is required to come before coverage
		// information, which is found in the doucment body, by the
		// [HL7 CDA R2 schema](https://hl7.org/cda/stds/core/2.0.1-sd/StructureDefinition-RecordTarget.html)
		switch se.Name.Local {
		case "recordTarget":
			var rt ccdapatientdemographics.RecordTarget
			if err := decoder.DecodeElement(&rt, &se); err != nil {
				return nil, fmt.Errorf("decode recordTarget: %w", err)
			}
			result.Demographics = rt.PatientRole
			classifyPatientRoleIDs(rt.PatientRole.IDs, &result)
			foundDemographics = true

		case "section":
			// Only decode sections after we have the header, looking specifically for Payers (48768-6)
			if !foundDemographics {
				continue
			}
			var sec ccdapatientdemographics.PayersSection
			if err := decoder.DecodeElement(&sec, &se); err != nil {
				continue // Skip non-matching sections safely
			}
			if sec.Code.Code == "48768-6" {
				extractInsuranceIDs(&sec, &result)
				// We now have demographics + all identifiers; stop reading the rest of the file
				return &result, nil
			}
		}
	}

	if !foundDemographics {
		return nil, errors.New("recordTarget not found")
	}
	return &result, nil
}

var fipsToState = map[string]string{
	"01": "AL", "02": "AK", "04": "AZ", "05": "AR", "06": "CA", "08": "CO", "09": "CT", "10": "DE", "11": "DC", "12": "FL", "13": "GA",
	"15": "HI", "16": "ID", "17": "IL", "18": "IN", "19": "IA", "20": "KS", "21": "KY", "22": "LA", "23": "ME", "24": "MD",
	"25": "MA", "26": "MI", "27": "MN", "28": "MS", "29": "MO", "30": "MT", "31": "NE", "32": "NV", "33": "NH", "34": "NJ",
	"35": "NM", "36": "NY", "37": "NC", "38": "ND", "39": "OH", "40": "OK", "41": "OR", "42": "PA", "44": "RI", "45": "SC",
	"46": "SD", "47": "TN", "48": "TX", "49": "UT", "50": "VT", "51": "VA", "53": "WA", "54": "WV", "55": "WI", "56": "WY",
}

// normalizeRoot strips "urn:oid:" prefixes so roots can be compared against OID strings.
func normalizeRoot(root string) string {
	return strings.TrimPrefix(root, "urn:oid:")
}

func classifyPatientRoleIDs(ids []ccdapatientdemographics.ID, out *ccdapatientdemographics.RawPatientData) {
	// Range by value: prefixing a driver-license Extension below must not
	// mutate the caller's slice (result.Demographics shares it via line 41).
	for _, id := range ids {
		if id.Extension == "" {
			continue
		}
		root := normalizeRoot(id.Root)
		switch {
		case root == "2.16.840.1.113883.4.1":
			out.SSN = id.Extension
			if len(id.Extension) >= 4 {
				out.SSNLast4 = id.Extension[len(id.Extension)-4:]
			}
		case strings.HasPrefix(root, "2.16.840.1.113883.4.3."):
			arc := strings.TrimPrefix(root, "2.16.840.1.113883.4.3.")

			// Zero-pad the arc (e.g. "4" -> "04") to match the TIGER keys.
			if len(arc) == 1 {
				arc = "0" + arc
			}

			// Unknown arcs stay unprefixed: without a known state code in
			// the OID, free-text AssigningAuthorityName is not trusted to
			// identify a state.
			if state, ok := fipsToState[arc]; ok {
				id.Extension = fmt.Sprintf("US-%s|%s", state, id.Extension)
			}
			out.DriversLicenses = append(out.DriversLicenses, id)
		case root == "2.16.840.1.113883.4.927" || root == "2.16.840.1.113883.4.572":
			// Medicare MBI or HICN
			out.InsuranceIDs = append(out.InsuranceIDs, id)
		default:
			// Treat facility-specific IDs as MRNs (keeping Root OID as Assigning Authority)
			out.MRNs = append(out.MRNs, id)
		}
	}
}

func extractInsuranceIDs(sec *ccdapatientdemographics.PayersSection, out *ccdapatientdemographics.RawPatientData) {
	for _, entry := range sec.Entries {
		for _, rel := range entry.Act.EntryRelationships {
			for _, part := range rel.Act.Participants {
				// "COV" indicates the covered party (patient/subscriber)
				if part.TypeCode == "COV" {
					for _, id := range part.ParticipantRole.IDs {
						if id.Extension != "" {
							out.InsuranceIDs = append(out.InsuranceIDs, id)
						}
					}
				}
			}
		}
	}
}
