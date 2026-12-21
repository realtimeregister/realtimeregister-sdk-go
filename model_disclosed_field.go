// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// DisclosedField A contact field whose public disclosure can be controlled.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type DisclosedField string

// The values of DisclosedField.
const (
	DisclosedFieldRegistryContactID DisclosedField = "registryContactId"
	DisclosedFieldEmail             DisclosedField = "email"
	DisclosedFieldName              DisclosedField = "name"
	DisclosedFieldOrganization      DisclosedField = "organization"
	DisclosedFieldAddressLine       DisclosedField = "addressLine"
	DisclosedFieldCity              DisclosedField = "city"
	DisclosedFieldPostalCode        DisclosedField = "postalCode"
	DisclosedFieldVoice             DisclosedField = "voice"
	DisclosedFieldFax               DisclosedField = "fax"
	DisclosedFieldCountry           DisclosedField = "country"
	DisclosedFieldState             DisclosedField = "state"
)

// rtrDisclosedFieldValues are the values of DisclosedField, in the order the api lists them.
var rtrDisclosedFieldValues = []DisclosedField{
	"registryContactId",
	"email",
	"name",
	"organization",
	"addressLine",
	"city",
	"postalCode",
	"voice",
	"fax",
	"country",
	"state",
}

// DisclosedFieldValues returns the values of DisclosedField this client knows.
func DisclosedFieldValues() []DisclosedField {
	return append([]DisclosedField(nil), rtrDisclosedFieldValues...)
}

func (v *DisclosedField) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("DisclosedField: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = DisclosedField(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v DisclosedField) IsValid() bool {
	for _, existing := range rtrDisclosedFieldValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v DisclosedField) Ptr() *DisclosedField {
	return &v
}
