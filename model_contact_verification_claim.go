// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactVerificationClaim A category of contact data verified during contact validation.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactVerificationClaim string

// The values of ContactVerificationClaim.
const (
	ContactVerificationClaimEmail        ContactVerificationClaim = "EMAIL"
	ContactVerificationClaimVoice        ContactVerificationClaim = "VOICE"
	ContactVerificationClaimName         ContactVerificationClaim = "NAME"
	ContactVerificationClaimAddress      ContactVerificationClaim = "ADDRESS"
	ContactVerificationClaimOrganization ContactVerificationClaim = "ORGANIZATION"
)

// rtrContactVerificationClaimValues are the values of ContactVerificationClaim, in the order the api lists them.
var rtrContactVerificationClaimValues = []ContactVerificationClaim{
	"EMAIL",
	"VOICE",
	"NAME",
	"ADDRESS",
	"ORGANIZATION",
}

// ContactVerificationClaimValues returns the values of ContactVerificationClaim this client knows.
func ContactVerificationClaimValues() []ContactVerificationClaim {
	return append([]ContactVerificationClaim(nil), rtrContactVerificationClaimValues...)
}

func (v *ContactVerificationClaim) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactVerificationClaim: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactVerificationClaim(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactVerificationClaim) IsValid() bool {
	for _, existing := range rtrContactVerificationClaimValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactVerificationClaim) Ptr() *ContactVerificationClaim {
	return &v
}
