// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// PostalInfoType Which postal address forms are provided.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type PostalInfoType string

// The values of PostalInfoType.
const (
	PostalInfoTypeInt  PostalInfoType = "INT"
	PostalInfoTypeLoc  PostalInfoType = "LOC"
	PostalInfoTypeBoth PostalInfoType = "BOTH"
)

// rtrPostalInfoTypeValues are the values of PostalInfoType, in the order the api lists them.
var rtrPostalInfoTypeValues = []PostalInfoType{
	"INT",
	"LOC",
	"BOTH",
}

// PostalInfoTypeValues returns the values of PostalInfoType this client knows.
func PostalInfoTypeValues() []PostalInfoType {
	return append([]PostalInfoType(nil), rtrPostalInfoTypeValues...)
}

func (v *PostalInfoType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("PostalInfoType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = PostalInfoType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v PostalInfoType) IsValid() bool {
	for _, existing := range rtrPostalInfoTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v PostalInfoType) Ptr() *PostalInfoType {
	return &v
}
