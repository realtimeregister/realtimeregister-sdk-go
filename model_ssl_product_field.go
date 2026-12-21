// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// SSLProductField A field that may be required or optional when ordering an SSL product.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type SSLProductField string

// The values of SSLProductField.
const (
	SSLProductFieldDCV          SSLProductField = "dcv"
	SSLProductFieldAddress      SSLProductField = "address"
	SSLProductFieldPostalCode   SSLProductField = "postalCode"
	SSLProductFieldSAN          SSLProductField = "san"
	SSLProductFieldApprover     SSLProductField = "approver"
	SSLProductFieldOrganization SSLProductField = "organization"
	SSLProductFieldDepartment   SSLProductField = "department"
	SSLProductFieldCity         SSLProductField = "city"
	SSLProductFieldCoc          SSLProductField = "coc"
	SSLProductFieldSaEmail      SSLProductField = "saEmail"
	SSLProductFieldCountry      SSLProductField = "country"
	SSLProductFieldState        SSLProductField = "state"
	SSLProductFieldDomainName   SSLProductField = "domainName"
	SSLProductFieldAuthKey      SSLProductField = "authKey"
	SSLProductFieldUniqueValue  SSLProductField = "uniqueValue"
)

// rtrSslProductFieldValues are the values of SSLProductField, in the order the api lists them.
var rtrSslProductFieldValues = []SSLProductField{
	"dcv",
	"address",
	"postalCode",
	"san",
	"approver",
	"organization",
	"department",
	"city",
	"coc",
	"saEmail",
	"country",
	"state",
	"domainName",
	"authKey",
	"uniqueValue",
}

// SSLProductFieldValues returns the values of SSLProductField this client knows.
func SSLProductFieldValues() []SSLProductField {
	return append([]SSLProductField(nil), rtrSslProductFieldValues...)
}

func (v *SSLProductField) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("SSLProductField: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = SSLProductField(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v SSLProductField) IsValid() bool {
	for _, existing := range rtrSslProductFieldValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v SSLProductField) Ptr() *SSLProductField {
	return &v
}
