// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CertificateRequestLanguage Language of a certificate request.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CertificateRequestLanguage string

// The values of CertificateRequestLanguage.
const (
	CertificateRequestLanguageEn CertificateRequestLanguage = "EN"
	CertificateRequestLanguageNl CertificateRequestLanguage = "NL"
	CertificateRequestLanguageFr CertificateRequestLanguage = "FR"
	CertificateRequestLanguageCn CertificateRequestLanguage = "CN"
	CertificateRequestLanguageDe CertificateRequestLanguage = "DE"
	CertificateRequestLanguageIt CertificateRequestLanguage = "IT"
	CertificateRequestLanguageJp CertificateRequestLanguage = "JP"
	CertificateRequestLanguageKr CertificateRequestLanguage = "KR"
	CertificateRequestLanguagePt CertificateRequestLanguage = "PT"
	CertificateRequestLanguageRu CertificateRequestLanguage = "RU"
	CertificateRequestLanguageEs CertificateRequestLanguage = "ES"
	CertificateRequestLanguageDk CertificateRequestLanguage = "DK"
	CertificateRequestLanguageSv CertificateRequestLanguage = "SV"
	CertificateRequestLanguageTr CertificateRequestLanguage = "TR"
)

// rtrCertificateRequestLanguageValues are the values of CertificateRequestLanguage, in the order the api lists them.
var rtrCertificateRequestLanguageValues = []CertificateRequestLanguage{
	"EN",
	"NL",
	"FR",
	"CN",
	"DE",
	"IT",
	"JP",
	"KR",
	"PT",
	"RU",
	"ES",
	"DK",
	"SV",
	"TR",
}

// CertificateRequestLanguageValues returns the values of CertificateRequestLanguage this client knows.
func CertificateRequestLanguageValues() []CertificateRequestLanguage {
	return append([]CertificateRequestLanguage(nil), rtrCertificateRequestLanguageValues...)
}

func (v *CertificateRequestLanguage) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CertificateRequestLanguage: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CertificateRequestLanguage(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CertificateRequestLanguage) IsValid() bool {
	for _, existing := range rtrCertificateRequestLanguageValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CertificateRequestLanguage) Ptr() *CertificateRequestLanguage {
	return &v
}
