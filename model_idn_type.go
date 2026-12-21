// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// IDNType The IDN standard the TLD applies:
//   - `IDNA2003` - IDNA2003
//   - `IDNA2008` - IDNA2008
//   - `UTS46` - UTS46
//   - `UTS46_2003` - UTS46 in 2003 mode
//   - `UTS46_2003_TRANSITIONAL` - UTS46 in 2003 transitional mode
//   - `IDNT` - IDNT
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type IDNType string

// The values of IDNType.
const (
	IDNTypeIdna2003              IDNType = "IDNA2003"
	IDNTypeIdna2008              IDNType = "IDNA2008"
	IDNTypeUts46                 IDNType = "UTS46"
	IDNTypeUts462003             IDNType = "UTS46_2003"
	IDNTypeUts462003Transitional IDNType = "UTS46_2003_TRANSITIONAL"
)

// rtrIdnTypeValues are the values of IDNType, in the order the api lists them.
var rtrIdnTypeValues = []IDNType{
	"IDNA2003",
	"IDNA2008",
	"UTS46",
	"UTS46_2003",
	"UTS46_2003_TRANSITIONAL",
}

// IDNTypeValues returns the values of IDNType this client knows.
func IDNTypeValues() []IDNType {
	return append([]IDNType(nil), rtrIdnTypeValues...)
}

func (v *IDNType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("IDNType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = IDNType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v IDNType) IsValid() bool {
	for _, existing := range rtrIdnTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v IDNType) Ptr() *IDNType {
	return &v
}
