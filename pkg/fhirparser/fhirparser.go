package fhirparser

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/poetic-systems/patient-demographics-parser/pkg/fhirpatientdemographics"
)

// StreamPatients reads from an io.Reader containing either a single Patient
// or a FHIR Bundle, invoking onPatient for every Patient resource found.
func StreamPatients(r io.Reader, onPatient func(fhirpatientdemographics.PatientDemographics) error) error {
	dec := json.NewDecoder(r)

	// Expect opening '{' of root object
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("expected JSON object, got %v", tok)
	}

	var isBundle bool
	// Buffer fields in case standalone Patient keys appear before "resourceType"
	var rootRaw map[string]json.RawMessage

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key := keyTok.(string)

		if key == "resourceType" {
			var resType string
			if err := dec.Decode(&resType); err != nil {
				return err
			}
			if resType == "Bundle" {
				isBundle = true
			} else if resType != "Patient" {
				// Skip non-Patient standalone resources
				return nil
			}
			continue
		}

		// Stream the "entry" array directly if this is a Bundle
		if isBundle && key == "entry" {
			if err := streamBundleEntries(dec, onPatient); err != nil {
				return err
			}
			continue
		}

		// Capture top-level fields if we haven't confirmed this is a Bundle yet
		if !isBundle {
			if rootRaw == nil {
				rootRaw = make(map[string]json.RawMessage)
			}
			var val json.RawMessage
			if err := dec.Decode(&val); err != nil {
				return err
			}
			rootRaw[key] = val
		} else {
			// Discard unneeded Bundle metadata (e.g., meta, link, total)
			var discard json.RawMessage
			if err := dec.Decode(&discard); err != nil {
				return err
			}
		}
	}

	// If it wasn't a Bundle (and didn't exit early as non-Patient), assemble the single Patient
	if !isBundle && len(rootRaw) > 0 {
		rootRaw["resourceType"] = json.RawMessage(`"Patient"`)
		b, err := json.Marshal(rootRaw)
		if err != nil {
			return err
		}
		var p fhirpatientdemographics.PatientDemographics
		if err := json.Unmarshal(b, &p); err != nil {
			return err
		}
		return onPatient(p)
	}

	return nil
}

func streamBundleEntries(dec *json.Decoder, onPatient func(fhirpatientdemographics.PatientDemographics) error) error {
	// Expect opening '[' of entry array
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return fmt.Errorf("expected '[' for Bundle.entry, got %v", tok)
	}

	type bundleEntry struct {
		Resource json.RawMessage `json:"resource"`
	}
	type resourceHeader struct {
		ResourceType string `json:"resourceType"`
	}

	for dec.More() {
		var entry bundleEntry
		if err := dec.Decode(&entry); err != nil {
			return err
		}
		if len(entry.Resource) == 0 {
			continue
		}

		// Fast-path check: only unmarshal full demographics if it's a Patient
		var header resourceHeader
		if err := json.Unmarshal(entry.Resource, &header); err != nil {
			continue
		}
		if header.ResourceType == "Patient" {
			var p fhirpatientdemographics.PatientDemographics
			if err := json.Unmarshal(entry.Resource, &p); err != nil {
				return err
			}
			if err := onPatient(p); err != nil {
				return err
			}
		}
	}

	// Consume closing ']'
	_, err = dec.Token()
	return err
}
