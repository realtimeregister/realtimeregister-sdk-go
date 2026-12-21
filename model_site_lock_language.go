// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// SiteLockLanguage Language for SiteLock content.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type SiteLockLanguage string

// The values of SiteLockLanguage.
const (
	SiteLockLanguageEn SiteLockLanguage = "EN"
	SiteLockLanguageDe SiteLockLanguage = "DE"
	SiteLockLanguageEs SiteLockLanguage = "ES"
	SiteLockLanguageFr SiteLockLanguage = "FR"
	SiteLockLanguageNl SiteLockLanguage = "NL"
	SiteLockLanguageIt SiteLockLanguage = "IT"
	SiteLockLanguagePt SiteLockLanguage = "PT"
	SiteLockLanguageEl SiteLockLanguage = "EL"
	SiteLockLanguageJp SiteLockLanguage = "JP"
	SiteLockLanguageZh SiteLockLanguage = "ZH"
)

// rtrSiteLockLanguageValues are the values of SiteLockLanguage, in the order the api lists them.
var rtrSiteLockLanguageValues = []SiteLockLanguage{
	"EN",
	"DE",
	"ES",
	"FR",
	"NL",
	"IT",
	"PT",
	"EL",
	"JP",
	"ZH",
}

// SiteLockLanguageValues returns the values of SiteLockLanguage this client knows.
func SiteLockLanguageValues() []SiteLockLanguage {
	return append([]SiteLockLanguage(nil), rtrSiteLockLanguageValues...)
}

func (v *SiteLockLanguage) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("SiteLockLanguage: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = SiteLockLanguage(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v SiteLockLanguage) IsValid() bool {
	for _, existing := range rtrSiteLockLanguageValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v SiteLockLanguage) Ptr() *SiteLockLanguage {
	return &v
}
