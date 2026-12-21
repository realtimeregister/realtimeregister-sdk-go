// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// IPVersion Version of the IP protocol:
//   - `V4` - IPv4
//   - `V6` - IPv6
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type IPVersion string

// The values of IPVersion.
const (
	IPVersionV4 IPVersion = "V4"
	IPVersionV6 IPVersion = "V6"
)

// rtrIpVersionValues are the values of IPVersion, in the order the api lists them.
var rtrIpVersionValues = []IPVersion{
	"V4",
	"V6",
}

// IPVersionValues returns the values of IPVersion this client knows.
func IPVersionValues() []IPVersion {
	return append([]IPVersion(nil), rtrIpVersionValues...)
}

func (v *IPVersion) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("IPVersion: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = IPVersion(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v IPVersion) IsValid() bool {
	for _, existing := range rtrIpVersionValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v IPVersion) Ptr() *IPVersion {
	return &v
}
