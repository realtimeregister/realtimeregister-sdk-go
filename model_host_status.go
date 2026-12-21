// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// HostStatus Status of a host.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type HostStatus string

// The values of HostStatus.
const (
	HostStatusOk                     HostStatus = "OK"
	HostStatusInactive               HostStatus = "INACTIVE"
	HostStatusLinked                 HostStatus = "LINKED"
	HostStatusPendingCreate          HostStatus = "PENDING_CREATE"
	HostStatusPendingTransfer        HostStatus = "PENDING_TRANSFER"
	HostStatusPendingUpdate          HostStatus = "PENDING_UPDATE"
	HostStatusClientUpdateProhibited HostStatus = "CLIENT_UPDATE_PROHIBITED"
	HostStatusServerUpdateProhibited HostStatus = "SERVER_UPDATE_PROHIBITED"
	HostStatusPendingDelete          HostStatus = "PENDING_DELETE"
	HostStatusClientDeleteProhibited HostStatus = "CLIENT_DELETE_PROHIBITED"
	HostStatusServerDeleteProhibited HostStatus = "SERVER_DELETE_PROHIBITED"
)

// rtrHostStatusValues are the values of HostStatus, in the order the api lists them.
var rtrHostStatusValues = []HostStatus{
	"OK",
	"INACTIVE",
	"LINKED",
	"PENDING_CREATE",
	"PENDING_TRANSFER",
	"PENDING_UPDATE",
	"CLIENT_UPDATE_PROHIBITED",
	"SERVER_UPDATE_PROHIBITED",
	"PENDING_DELETE",
	"CLIENT_DELETE_PROHIBITED",
	"SERVER_DELETE_PROHIBITED",
}

// HostStatusValues returns the values of HostStatus this client knows.
func HostStatusValues() []HostStatus {
	return append([]HostStatus(nil), rtrHostStatusValues...)
}

func (v *HostStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("HostStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = HostStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v HostStatus) IsValid() bool {
	for _, existing := range rtrHostStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v HostStatus) Ptr() *HostStatus {
	return &v
}
