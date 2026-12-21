// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CertificateType Type of SSL certificate.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CertificateType string

// The values of CertificateType.
const (
	CertificateTypeSingleDomain     CertificateType = "SINGLE_DOMAIN"
	CertificateTypeMultiDomain      CertificateType = "MULTI_DOMAIN"
	CertificateTypeWildcard         CertificateType = "WILDCARD"
	CertificateTypeACMESubscription CertificateType = "ACME_SUBSCRIPTION"
)

// rtrCertificateTypeValues are the values of CertificateType, in the order the api lists them.
var rtrCertificateTypeValues = []CertificateType{
	"SINGLE_DOMAIN",
	"MULTI_DOMAIN",
	"WILDCARD",
	"ACME_SUBSCRIPTION",
}

// CertificateTypeValues returns the values of CertificateType this client knows.
func CertificateTypeValues() []CertificateType {
	return append([]CertificateType(nil), rtrCertificateTypeValues...)
}

func (v *CertificateType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CertificateType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CertificateType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CertificateType) IsValid() bool {
	for _, existing := range rtrCertificateTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CertificateType) Ptr() *CertificateType {
	return &v
}
