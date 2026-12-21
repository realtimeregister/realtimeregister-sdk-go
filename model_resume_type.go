// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ResumeType The way a process can be resumed:
//   - `PROVIDER` - Provider
//   - `TIMER` - Timer
//   - `MANUAL` - Manual
//   - `INTERNAL` - Internal
//   - `RESEND` - Resend is allowed
//   - `CANCEL` - Cancel is allowed
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ResumeType string

// The values of ResumeType.
const (
	ResumeTypeProvider ResumeType = "PROVIDER"
	ResumeTypeTimer    ResumeType = "TIMER"
	ResumeTypeManual   ResumeType = "MANUAL"
	ResumeTypeInternal ResumeType = "INTERNAL"
	ResumeTypeResend   ResumeType = "RESEND"
	ResumeTypeCancel   ResumeType = "CANCEL"
)

// rtrResumeTypeValues are the values of ResumeType, in the order the api lists them.
var rtrResumeTypeValues = []ResumeType{
	"PROVIDER",
	"TIMER",
	"MANUAL",
	"INTERNAL",
	"RESEND",
	"CANCEL",
}

// ResumeTypeValues returns the values of ResumeType this client knows.
func ResumeTypeValues() []ResumeType {
	return append([]ResumeType(nil), rtrResumeTypeValues...)
}

func (v *ResumeType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ResumeType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ResumeType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ResumeType) IsValid() bool {
	for _, existing := range rtrResumeTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ResumeType) Ptr() *ResumeType {
	return &v
}
