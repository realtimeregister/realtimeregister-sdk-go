// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CAARecordStatus is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CAARecordStatus string

// The values of CAARecordStatus.
const (
	CAARecordStatusUnknown                 CAARecordStatus = "UNKNOWN"
	CAARecordStatusValid                   CAARecordStatus = "VALID"
	CAARecordStatusInvalid                 CAARecordStatus = "INVALID"
	CAARecordStatusWaiting                 CAARecordStatus = "WAITING"
	CAARecordStatusEmpty                   CAARecordStatus = "EMPTY"
	CAARecordStatusTimeout                 CAARecordStatus = "TIMEOUT"
	CAARecordStatusUnrecognizedCriticalTag CAARecordStatus = "UNRECOGNIZED_CRITICAL_TAG"
	CAARecordStatusMalformedResponse       CAARecordStatus = "MALFORMED_RESPONSE"
)

// rtrCaaRecordStatusValues are the values of CAARecordStatus, in the order the api lists them.
var rtrCaaRecordStatusValues = []CAARecordStatus{
	"UNKNOWN",
	"VALID",
	"INVALID",
	"WAITING",
	"EMPTY",
	"TIMEOUT",
	"UNRECOGNIZED_CRITICAL_TAG",
	"MALFORMED_RESPONSE",
}

// CAARecordStatusValues returns the values of CAARecordStatus this client knows.
func CAARecordStatusValues() []CAARecordStatus {
	return append([]CAARecordStatus(nil), rtrCaaRecordStatusValues...)
}

func (v *CAARecordStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CAARecordStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CAARecordStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CAARecordStatus) IsValid() bool {
	for _, existing := range rtrCaaRecordStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CAARecordStatus) Ptr() *CAARecordStatus {
	return &v
}
