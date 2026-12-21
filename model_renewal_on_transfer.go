// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// RenewalOnTransfer Indicates if a renewal is charged when a transfer is initiated:
//   - `RENEW_UNLESS_GRACE` - A renewal is charged unless the domain is in a grace period
//   - `NEW_PERIOD` - A new period is added and charged
//   - `NO_CHANGE` - The expiry date does not change and nothing is charged
//   - `RENEWAL` - A renewal is always charged
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type RenewalOnTransfer string

// The values of RenewalOnTransfer.
const (
	RenewalOnTransferRenewUnlessGrace RenewalOnTransfer = "RENEW_UNLESS_GRACE"
	RenewalOnTransferNewPeriod        RenewalOnTransfer = "NEW_PERIOD"
	RenewalOnTransferNoChange         RenewalOnTransfer = "NO_CHANGE"
	RenewalOnTransferRenewal          RenewalOnTransfer = "RENEWAL"
)

// rtrRenewalOnTransferValues are the values of RenewalOnTransfer, in the order the api lists them.
var rtrRenewalOnTransferValues = []RenewalOnTransfer{
	"RENEW_UNLESS_GRACE",
	"NEW_PERIOD",
	"NO_CHANGE",
	"RENEWAL",
}

// RenewalOnTransferValues returns the values of RenewalOnTransfer this client knows.
func RenewalOnTransferValues() []RenewalOnTransfer {
	return append([]RenewalOnTransfer(nil), rtrRenewalOnTransferValues...)
}

func (v *RenewalOnTransfer) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("RenewalOnTransfer: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = RenewalOnTransfer(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v RenewalOnTransfer) IsValid() bool {
	for _, existing := range rtrRenewalOnTransferValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v RenewalOnTransfer) Ptr() *RenewalOnTransfer {
	return &v
}
