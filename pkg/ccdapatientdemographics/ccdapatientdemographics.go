package ccdapatientdemographics

type ID struct {
	Root                   string `xml:"root,attr"`
	Extension              string `xml:"extension,attr"`
	AssigningAuthorityName string `xml:"assigningAuthorityName,attr"`
}

type RecordTarget struct {
	PatientRole PatientRole `xml:"patientRole"`
}

type PatientRole struct {
	IDs       []ID      `xml:"id"`
	Addresses []Address `xml:"addr"`
	Telecoms  []Telecom `xml:"telecom"`
	Patient   Patient   `xml:"patient"`
}

type Patient struct {
	Names                    []Name     `xml:"name"`
	AdministrativeGenderCode Code       `xml:"administrativeGenderCode"`
	BirthTime                Value      `xml:"birthTime"`
	Birthplace               Birthplace `xml:"birthplace"`
}

// Given is a <given> name part. Qualifier "CL" marks the name the person is
// called by (a nickname).
type Given struct {
	Qualifier string `xml:"qualifier,attr"`
	Value     string `xml:",chardata"`
}

type Name struct {
	Use    string  `xml:"use,attr"`
	Givens []Given `xml:"given"`
	Family string  `xml:"family"`
	Suffix string  `xml:"suffix"`
	Text   string  `xml:",chardata"`
}

type Address struct {
	Use         string   `xml:"use,attr"`
	StreetLines []string `xml:"streetAddressLine"`
	City        string   `xml:"city"`
	State       string   `xml:"state"`
	PostalCode  string   `xml:"postalCode"`
}

type Telecom struct {
	Use   string `xml:"use,attr"`
	Value string `xml:"value,attr"`
}

type Birthplace struct {
	Place struct {
		Addr Address `xml:"addr"`
	} `xml:"place"`
}

type Code struct {
	Code        string `xml:"code,attr"`
	CodeSystem  string `xml:"codeSystem,attr"`
	DisplayName string `xml:"displayName,attr"`
}

type Value struct {
	Value string `xml:"value,attr"`
}

// Payers Section Structs (LOINC 48768-6)
type PayersSection struct {
	Code    Code         `xml:"code"`
	Entries []PayerEntry `xml:"entry"`
}

type PayerEntry struct {
	Act struct {
		// Coverage Activity acts contain nested Policy Activities
		EntryRelationships []struct {
			Act struct {
				IDs          []ID `xml:"id"` // Group/Plan IDs
				Participants []struct {
					TypeCode        string `xml:"typeCode,attr"` // "COV" = Covered Party
					ParticipantRole struct {
						IDs []ID `xml:"id"` // Subscriber / Member ID
					} `xml:"participantRole"`
				} `xml:"participant"`
			} `xml:"act"`
		} `xml:"entryRelationship"`
	} `xml:"act"`
}

type RawPatientData struct {
	Demographics    PatientRole
	MRNs            []ID
	SSN             string
	SSNLast4        string
	DriversLicenses []ID
	InsuranceIDs    []ID
	OtherIDs        []ID
}
