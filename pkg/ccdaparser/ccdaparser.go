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

func classifyPatientRoleIDs(ids []ccdapatientdemographics.ID, out *ccdapatientdemographics.RawPatientData) {
	for _, id := range ids {
		if id.Extension == "" {
			continue
		}
		switch {
		case id.Root == "2.16.840.1.113883.4.1":
			out.SSN = id.Extension
			if len(id.Extension) >= 4 {
				out.SSNLast4 = id.Extension[len(id.Extension)-4:]
			}
		case strings.HasPrefix(id.Root, "2.16.840.1.113883.4.3."):
			// TODO: capture the issuing state from the FIPS code in id.Root
			out.DriversLicenses = append(out.DriversLicenses, id)
		case id.Root == "2.16.840.1.113883.4.927" || id.Root == "2.16.840.1.113883.4.572":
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
