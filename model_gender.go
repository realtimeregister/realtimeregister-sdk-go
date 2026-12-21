// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// Gender is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type Gender string

// The values of Gender.
const (
	GenderUnknown Gender = "UNKNOWN"
	GenderMale    Gender = "MALE"
	GenderFemale  Gender = "FEMALE"
)

// rtrGenderValues are the values of Gender, in the order the api lists them.
var rtrGenderValues = []Gender{
	"UNKNOWN",
	"MALE",
	"FEMALE",
}

// GenderValues returns the values of Gender this client knows.
func GenderValues() []Gender {
	return append([]Gender(nil), rtrGenderValues...)
}

func (v *Gender) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("Gender: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = Gender(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v Gender) IsValid() bool {
	for _, existing := range rtrGenderValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v Gender) Ptr() *Gender {
	return &v
}
