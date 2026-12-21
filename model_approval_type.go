// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ApprovalType Indicates for whom you are acting as a designated agent:
//   - `NONE` - Not acting as designated agent
//   - `OLD` - Designated agent for the old registrant
//   - `NEW` - Designated agent for the new registrant
//   - `BOTH` - Designated agent for both the old and the new registrant
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ApprovalType string

// The values of ApprovalType.
const (
	ApprovalTypeNone ApprovalType = "NONE"
	ApprovalTypeOld  ApprovalType = "OLD"
	ApprovalTypeNew  ApprovalType = "NEW"
	ApprovalTypeBoth ApprovalType = "BOTH"
)

// rtrApprovalTypeValues are the values of ApprovalType, in the order the api lists them.
var rtrApprovalTypeValues = []ApprovalType{
	"NONE",
	"OLD",
	"NEW",
	"BOTH",
}

// ApprovalTypeValues returns the values of ApprovalType this client knows.
func ApprovalTypeValues() []ApprovalType {
	return append([]ApprovalType(nil), rtrApprovalTypeValues...)
}

func (v *ApprovalType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ApprovalType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ApprovalType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ApprovalType) IsValid() bool {
	for _, existing := range rtrApprovalTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ApprovalType) Ptr() *ApprovalType {
	return &v
}
