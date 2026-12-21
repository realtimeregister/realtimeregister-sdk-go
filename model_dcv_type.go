// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// DCVType The validation type used for a DCV entry
//   - `EMAIL` - Email
//   - `FILE` - File
//   - `DNS` - DNS
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type DCVType string

// The values of DCVType.
const (
	DCVTypeEmail DCVType = "EMAIL"
	DCVTypeFile  DCVType = "FILE"
	DCVTypeDNS   DCVType = "DNS"
)

// rtrDcvTypeValues are the values of DCVType, in the order the api lists them.
var rtrDcvTypeValues = []DCVType{
	"EMAIL",
	"FILE",
	"DNS",
}

// DCVTypeValues returns the values of DCVType this client knows.
func DCVTypeValues() []DCVType {
	return append([]DCVType(nil), rtrDcvTypeValues...)
}

func (v *DCVType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("DCVType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = DCVType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v DCVType) IsValid() bool {
	for _, existing := range rtrDcvTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v DCVType) Ptr() *DCVType {
	return &v
}
