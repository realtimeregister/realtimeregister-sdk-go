// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CertificateStatus Lifecycle status of a certificate.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CertificateStatus string

// The values of CertificateStatus.
const (
	CertificateStatusActive    CertificateStatus = "ACTIVE"
	CertificateStatusCancelled CertificateStatus = "CANCELLED"
	CertificateStatusExpired   CertificateStatus = "EXPIRED"
	CertificateStatusReissued  CertificateStatus = "REISSUED"
	CertificateStatusRevoked   CertificateStatus = "REVOKED"
	CertificateStatusRenewed   CertificateStatus = "RENEWED"
)

// rtrCertificateStatusValues are the values of CertificateStatus, in the order the api lists them.
var rtrCertificateStatusValues = []CertificateStatus{
	"ACTIVE",
	"CANCELLED",
	"EXPIRED",
	"REISSUED",
	"REVOKED",
	"RENEWED",
}

// CertificateStatusValues returns the values of CertificateStatus this client knows.
func CertificateStatusValues() []CertificateStatus {
	return append([]CertificateStatus(nil), rtrCertificateStatusValues...)
}

func (v *CertificateStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CertificateStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CertificateStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CertificateStatus) IsValid() bool {
	for _, existing := range rtrCertificateStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CertificateStatus) Ptr() *CertificateStatus {
	return &v
}
