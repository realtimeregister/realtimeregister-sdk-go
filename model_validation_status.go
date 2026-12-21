// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ValidationStatus is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ValidationStatus string

// The values of ValidationStatus.
const (
	ValidationStatusWaiting   ValidationStatus = "WAITING"
	ValidationStatusAttention ValidationStatus = "ATTENTION"
	ValidationStatusValidated ValidationStatus = "VALIDATED"
)

// rtrValidationStatusValues are the values of ValidationStatus, in the order the api lists them.
var rtrValidationStatusValues = []ValidationStatus{
	"WAITING",
	"ATTENTION",
	"VALIDATED",
}

// ValidationStatusValues returns the values of ValidationStatus this client knows.
func ValidationStatusValues() []ValidationStatus {
	return append([]ValidationStatus(nil), rtrValidationStatusValues...)
}

func (v *ValidationStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ValidationStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ValidationStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ValidationStatus) IsValid() bool {
	for _, existing := range rtrValidationStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ValidationStatus) Ptr() *ValidationStatus {
	return &v
}
