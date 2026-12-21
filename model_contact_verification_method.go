// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactVerificationMethod Method used to validate a contact.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactVerificationMethod string

// The values of ContactVerificationMethod.
const (
	ContactVerificationMethodReachability       ContactVerificationMethod = "REACHABILITY"
	ContactVerificationMethodElectronicDocument ContactVerificationMethod = "ELECTRONIC_DOCUMENT"
	ContactVerificationMethodPhysicalDocument   ContactVerificationMethod = "PHYSICAL_DOCUMENT"
	ContactVerificationMethodEidAuth            ContactVerificationMethod = "EID_AUTH"
	ContactVerificationMethodTransaction        ContactVerificationMethod = "TRANSACTION"
	ContactVerificationMethodData               ContactVerificationMethod = "DATA"
)

// rtrContactVerificationMethodValues are the values of ContactVerificationMethod, in the order the api lists them.
var rtrContactVerificationMethodValues = []ContactVerificationMethod{
	"REACHABILITY",
	"ELECTRONIC_DOCUMENT",
	"PHYSICAL_DOCUMENT",
	"EID_AUTH",
	"TRANSACTION",
	"DATA",
}

// ContactVerificationMethodValues returns the values of ContactVerificationMethod this client knows.
func ContactVerificationMethodValues() []ContactVerificationMethod {
	return append([]ContactVerificationMethod(nil), rtrContactVerificationMethodValues...)
}

func (v *ContactVerificationMethod) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactVerificationMethod: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactVerificationMethod(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactVerificationMethod) IsValid() bool {
	for _, existing := range rtrContactVerificationMethodValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactVerificationMethod) Ptr() *ContactVerificationMethod {
	return &v
}
