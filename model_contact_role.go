// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactRole The contact role
//   - `ADMIN` - Administrative contact
//   - `BILLING` - Billing contact
//   - `TECH` - Technical contact
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactRole string

// The values of ContactRole.
const (
	ContactRoleAdmin   ContactRole = "ADMIN"
	ContactRoleTech    ContactRole = "TECH"
	ContactRoleBilling ContactRole = "BILLING"
)

// rtrContactRoleValues are the values of ContactRole, in the order the api lists them.
var rtrContactRoleValues = []ContactRole{
	"ADMIN",
	"TECH",
	"BILLING",
}

// ContactRoleValues returns the values of ContactRole this client knows.
func ContactRoleValues() []ContactRole {
	return append([]ContactRole(nil), rtrContactRoleValues...)
}

func (v *ContactRole) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactRole: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactRole(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactRole) IsValid() bool {
	for _, existing := range rtrContactRoleValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactRole) Ptr() *ContactRole {
	return &v
}
