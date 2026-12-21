// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// PremiumSupport Type of premium support the TLD offers:
//   - `NO` - Premium domains are not supported
//   - `REGULAR` - Premium domains are supported
//   - `CREATE_ONLY` - Premium pricing only applies on create
//   - `TRANSFER_FROM_REGISTRY` - Premium pricing is retrieved from the registry on transfer
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type PremiumSupport string

// The values of PremiumSupport.
const (
	PremiumSupportNo                   PremiumSupport = "NO"
	PremiumSupportRegular              PremiumSupport = "REGULAR"
	PremiumSupportCreateOnly           PremiumSupport = "CREATE_ONLY"
	PremiumSupportTransferFromRegistry PremiumSupport = "TRANSFER_FROM_REGISTRY"
)

// rtrPremiumSupportValues are the values of PremiumSupport, in the order the api lists them.
var rtrPremiumSupportValues = []PremiumSupport{
	"NO",
	"REGULAR",
	"CREATE_ONLY",
	"TRANSFER_FROM_REGISTRY",
}

// PremiumSupportValues returns the values of PremiumSupport this client knows.
func PremiumSupportValues() []PremiumSupport {
	return append([]PremiumSupport(nil), rtrPremiumSupportValues...)
}

func (v *PremiumSupport) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("PremiumSupport: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = PremiumSupport(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v PremiumSupport) IsValid() bool {
	for _, existing := range rtrPremiumSupportValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v PremiumSupport) Ptr() *PremiumSupport {
	return &v
}
