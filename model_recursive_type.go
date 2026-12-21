// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// RecursiveType The recursion type for recursive registry calls:
//   - `NONE` - No recursion
//   - `AUTHCODE` - No recursion, also no partial info when auth code is invalid
//   - `ALL` - All (Hosts & Contacts)
//   - `CONTACTS` - Contacts used on the domain are queried
//   - `HOSTS` - Child hosts of the domain are queried
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type RecursiveType string

// The values of RecursiveType.
const (
	RecursiveTypeAuthcode RecursiveType = "AUTHCODE"
	RecursiveTypeNone     RecursiveType = "NONE"
	RecursiveTypeAll      RecursiveType = "ALL"
	RecursiveTypeContacts RecursiveType = "CONTACTS"
	RecursiveTypeHosts    RecursiveType = "HOSTS"
)

// rtrRecursiveTypeValues are the values of RecursiveType, in the order the api lists them.
var rtrRecursiveTypeValues = []RecursiveType{
	"AUTHCODE",
	"NONE",
	"ALL",
	"CONTACTS",
	"HOSTS",
}

// RecursiveTypeValues returns the values of RecursiveType this client knows.
func RecursiveTypeValues() []RecursiveType {
	return append([]RecursiveType(nil), rtrRecursiveTypeValues...)
}

func (v *RecursiveType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("RecursiveType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = RecursiveType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v RecursiveType) IsValid() bool {
	for _, existing := range rtrRecursiveTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v RecursiveType) Ptr() *RecursiveType {
	return &v
}
