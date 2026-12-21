// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ACMESubscriptionStatus The status of the ACME subscription
//   - `ACTIVE` - ACME subscription is active
//   - `SUSPENDED` - ACME subscription is suspended
//   - `PENDING_ORGANIZATION_VALIDATION` - ACME subscription is pending completion of organization validation
//   - `REVOKED` - ACME subscription is revoked
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ACMESubscriptionStatus string

// The values of ACMESubscriptionStatus.
const (
	ACMESubscriptionStatusActive                        ACMESubscriptionStatus = "ACTIVE"
	ACMESubscriptionStatusSuspended                     ACMESubscriptionStatus = "SUSPENDED"
	ACMESubscriptionStatusPendingOrganizationValidation ACMESubscriptionStatus = "PENDING_ORGANIZATION_VALIDATION"
	ACMESubscriptionStatusRevoked                       ACMESubscriptionStatus = "REVOKED"
)

// rtrAcmeSubscriptionStatusValues are the values of ACMESubscriptionStatus, in the order the api lists them.
var rtrAcmeSubscriptionStatusValues = []ACMESubscriptionStatus{
	"ACTIVE",
	"SUSPENDED",
	"PENDING_ORGANIZATION_VALIDATION",
	"REVOKED",
}

// ACMESubscriptionStatusValues returns the values of ACMESubscriptionStatus this client knows.
func ACMESubscriptionStatusValues() []ACMESubscriptionStatus {
	return append([]ACMESubscriptionStatus(nil), rtrAcmeSubscriptionStatusValues...)
}

func (v *ACMESubscriptionStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ACMESubscriptionStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ACMESubscriptionStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ACMESubscriptionStatus) IsValid() bool {
	for _, existing := range rtrAcmeSubscriptionStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ACMESubscriptionStatus) Ptr() *ACMESubscriptionStatus {
	return &v
}
