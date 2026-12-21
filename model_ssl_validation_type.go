// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// SSLValidationType Validation level of an SSL certificate.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type SSLValidationType string

// The values of SSLValidationType.
const (
	SSLValidationTypeDomainValidation       SSLValidationType = "DOMAIN_VALIDATION"
	SSLValidationTypeOrganizationValidation SSLValidationType = "ORGANIZATION_VALIDATION"
	SSLValidationTypeExtendedValidation     SSLValidationType = "EXTENDED_VALIDATION"
)

// rtrSslValidationTypeValues are the values of SSLValidationType, in the order the api lists them.
var rtrSslValidationTypeValues = []SSLValidationType{
	"DOMAIN_VALIDATION",
	"ORGANIZATION_VALIDATION",
	"EXTENDED_VALIDATION",
}

// SSLValidationTypeValues returns the values of SSLValidationType this client knows.
func SSLValidationTypeValues() []SSLValidationType {
	return append([]SSLValidationType(nil), rtrSslValidationTypeValues...)
}

func (v *SSLValidationType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("SSLValidationType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = SSLValidationType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v SSLValidationType) IsValid() bool {
	for _, existing := range rtrSslValidationTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v SSLValidationType) Ptr() *SSLValidationType {
	return &v
}
