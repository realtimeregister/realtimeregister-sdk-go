// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// RiskStatus is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type RiskStatus string

// The values of RiskStatus.
const (
	RiskStatusPassed  RiskStatus = "PASSED"
	RiskStatusWaiting RiskStatus = "WAITING"
	RiskStatusFailed  RiskStatus = "FAILED"
)

// rtrRiskStatusValues are the values of RiskStatus, in the order the api lists them.
var rtrRiskStatusValues = []RiskStatus{
	"PASSED",
	"WAITING",
	"FAILED",
}

// RiskStatusValues returns the values of RiskStatus this client knows.
func RiskStatusValues() []RiskStatus {
	return append([]RiskStatus(nil), rtrRiskStatusValues...)
}

func (v *RiskStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("RiskStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = RiskStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v RiskStatus) IsValid() bool {
	for _, existing := range rtrRiskStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v RiskStatus) Ptr() *RiskStatus {
	return &v
}
