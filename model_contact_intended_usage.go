// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactIntendedUsage The role a contact is intended to fill.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactIntendedUsage string

// The values of ContactIntendedUsage.
const (
	ContactIntendedUsageRegistrant ContactIntendedUsage = "REGISTRANT"
	ContactIntendedUsageAdmin      ContactIntendedUsage = "ADMIN"
	ContactIntendedUsageBilling    ContactIntendedUsage = "BILLING"
	ContactIntendedUsageTech       ContactIntendedUsage = "TECH"
)

// rtrContactIntendedUsageValues are the values of ContactIntendedUsage, in the order the api lists them.
var rtrContactIntendedUsageValues = []ContactIntendedUsage{
	"REGISTRANT",
	"ADMIN",
	"BILLING",
	"TECH",
}

// ContactIntendedUsageValues returns the values of ContactIntendedUsage this client knows.
func ContactIntendedUsageValues() []ContactIntendedUsage {
	return append([]ContactIntendedUsage(nil), rtrContactIntendedUsageValues...)
}

func (v *ContactIntendedUsage) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactIntendedUsage: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactIntendedUsage(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactIntendedUsage) IsValid() bool {
	for _, existing := range rtrContactIntendedUsageValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactIntendedUsage) Ptr() *ContactIntendedUsage {
	return &v
}
