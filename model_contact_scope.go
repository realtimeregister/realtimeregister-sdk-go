// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactScope The scope for the usage of a contact:
//   - `REGISTRY` - The contact is stored at the registry
//   - `REGISTRY_PARTIAL` - Part of the contact is stored at the registry
//   - `REGISTRAR` - The contact is only stored at the registrar
//   - `IGNORED` - The contact is not used
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactScope string

// The values of ContactScope.
const (
	ContactScopeRegistry        ContactScope = "REGISTRY"
	ContactScopeRegistryPartial ContactScope = "REGISTRY_PARTIAL"
	ContactScopeRegistrar       ContactScope = "REGISTRAR"
	ContactScopeIgnored         ContactScope = "IGNORED"
)

// rtrContactScopeValues are the values of ContactScope, in the order the api lists them.
var rtrContactScopeValues = []ContactScope{
	"REGISTRY",
	"REGISTRY_PARTIAL",
	"REGISTRAR",
	"IGNORED",
}

// ContactScopeValues returns the values of ContactScope this client knows.
func ContactScopeValues() []ContactScope {
	return append([]ContactScope(nil), rtrContactScopeValues...)
}

func (v *ContactScope) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactScope: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactScope(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactScope) IsValid() bool {
	for _, existing := range rtrContactScopeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactScope) Ptr() *ContactScope {
	return &v
}
