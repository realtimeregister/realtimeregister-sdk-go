// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ProcessStatus The status of the process:
//   - `NEW` - New
//   - `VALIDATED` - Validated
//   - `RUNNING` - Running
//   - `COMPLETED` - Completed
//   - `INVALID` - Invalid
//   - `CANCELLED` - Cancelled
//   - `FAILED` - Failed
//   - `IN_DOUBT` - In unresolved error state
//   - `SCHEDULED` - Scheduled
//   - `SUSPENDED` - Suspended
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ProcessStatus string

// The values of ProcessStatus.
const (
	ProcessStatusNew       ProcessStatus = "NEW"
	ProcessStatusValidated ProcessStatus = "VALIDATED"
	ProcessStatusRunning   ProcessStatus = "RUNNING"
	ProcessStatusCompleted ProcessStatus = "COMPLETED"
	ProcessStatusInvalid   ProcessStatus = "INVALID"
	ProcessStatusCancelled ProcessStatus = "CANCELLED"
	ProcessStatusFailed    ProcessStatus = "FAILED"
	ProcessStatusInDoubt   ProcessStatus = "IN_DOUBT"
	ProcessStatusScheduled ProcessStatus = "SCHEDULED"
	ProcessStatusSuspended ProcessStatus = "SUSPENDED"
)

// rtrProcessStatusValues are the values of ProcessStatus, in the order the api lists them.
var rtrProcessStatusValues = []ProcessStatus{
	"NEW",
	"VALIDATED",
	"RUNNING",
	"COMPLETED",
	"INVALID",
	"CANCELLED",
	"FAILED",
	"IN_DOUBT",
	"SCHEDULED",
	"SUSPENDED",
}

// ProcessStatusValues returns the values of ProcessStatus this client knows.
func ProcessStatusValues() []ProcessStatus {
	return append([]ProcessStatus(nil), rtrProcessStatusValues...)
}

func (v *ProcessStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ProcessStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ProcessStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ProcessStatus) IsValid() bool {
	for _, existing := range rtrProcessStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ProcessStatus) Ptr() *ProcessStatus {
	return &v
}
