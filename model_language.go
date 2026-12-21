// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// Language is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type Language string

// The values of Language.
const (
	LanguageEn Language = "EN"
	LanguageNl Language = "NL"
)

// rtrLanguageValues are the values of Language, in the order the api lists them.
var rtrLanguageValues = []Language{
	"EN",
	"NL",
}

// LanguageValues returns the values of Language this client knows.
func LanguageValues() []Language {
	return append([]Language(nil), rtrLanguageValues...)
}

func (v *Language) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("Language: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = Language(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v Language) IsValid() bool {
	for _, existing := range rtrLanguageValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v Language) Ptr() *Language {
	return &v
}
