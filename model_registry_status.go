// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// RegistryStatus is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type RegistryStatus string

// The values of RegistryStatus.
const (
	RegistryStatusClientApproved        RegistryStatus = "CLIENT_APPROVED"
	RegistryStatusClientCancelled       RegistryStatus = "CLIENT_CANCELLED"
	RegistryStatusClientRejected        RegistryStatus = "CLIENT_REJECTED"
	RegistryStatusServerRejected        RegistryStatus = "SERVER_REJECTED"
	RegistryStatusPending               RegistryStatus = "PENDING"
	RegistryStatusServerApproved        RegistryStatus = "SERVER_APPROVED"
	RegistryStatusServerCancelled       RegistryStatus = "SERVER_CANCELLED"
	RegistryStatusApprovalRequired      RegistryStatus = "APPROVAL_REQUIRED"
	RegistryStatusApprovalRequested     RegistryStatus = "APPROVAL_REQUESTED"
	RegistryStatusCompleted             RegistryStatus = "COMPLETED"
	RegistryStatusFailed                RegistryStatus = "FAILED"
	RegistryStatusCancelled             RegistryStatus = "CANCELLED"
	RegistryStatusRestoreReportRequired RegistryStatus = "RESTORE_REPORT_REQUIRED"
)

// rtrRegistryStatusValues are the values of RegistryStatus, in the order the api lists them.
var rtrRegistryStatusValues = []RegistryStatus{
	"CLIENT_APPROVED",
	"CLIENT_CANCELLED",
	"CLIENT_REJECTED",
	"SERVER_REJECTED",
	"PENDING",
	"SERVER_APPROVED",
	"SERVER_CANCELLED",
	"APPROVAL_REQUIRED",
	"APPROVAL_REQUESTED",
	"COMPLETED",
	"FAILED",
	"CANCELLED",
	"RESTORE_REPORT_REQUIRED",
}

// RegistryStatusValues returns the values of RegistryStatus this client knows.
func RegistryStatusValues() []RegistryStatus {
	return append([]RegistryStatus(nil), rtrRegistryStatusValues...)
}

func (v *RegistryStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("RegistryStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = RegistryStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v RegistryStatus) IsValid() bool {
	for _, existing := range rtrRegistryStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v RegistryStatus) Ptr() *RegistryStatus {
	return &v
}
