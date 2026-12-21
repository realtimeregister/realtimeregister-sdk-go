// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactStatus Status of a contact.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactStatus string

// The values of ContactStatus.
const (
	ContactStatusOk                       ContactStatus = "OK"
	ContactStatusPendingTransfer          ContactStatus = "PENDING_TRANSFER"
	ContactStatusClientTransferProhibited ContactStatus = "CLIENT_TRANSFER_PROHIBITED"
	ContactStatusServerTransferProhibited ContactStatus = "SERVER_TRANSFER_PROHIBITED"
	ContactStatusPendingUpdate            ContactStatus = "PENDING_UPDATE"
	ContactStatusClientUpdateProhibited   ContactStatus = "CLIENT_UPDATE_PROHIBITED"
	ContactStatusServerUpdateProhibited   ContactStatus = "SERVER_UPDATE_PROHIBITED"
	ContactStatusPendingDelete            ContactStatus = "PENDING_DELETE"
	ContactStatusClientDeleteProhibited   ContactStatus = "CLIENT_DELETE_PROHIBITED"
	ContactStatusServerDeleteProhibited   ContactStatus = "SERVER_DELETE_PROHIBITED"
	ContactStatusPendingCreate            ContactStatus = "PENDING_CREATE"
	ContactStatusLinked                   ContactStatus = "LINKED"
)

// rtrContactStatusValues are the values of ContactStatus, in the order the api lists them.
var rtrContactStatusValues = []ContactStatus{
	"OK",
	"PENDING_TRANSFER",
	"CLIENT_TRANSFER_PROHIBITED",
	"SERVER_TRANSFER_PROHIBITED",
	"PENDING_UPDATE",
	"CLIENT_UPDATE_PROHIBITED",
	"SERVER_UPDATE_PROHIBITED",
	"PENDING_DELETE",
	"CLIENT_DELETE_PROHIBITED",
	"SERVER_DELETE_PROHIBITED",
	"PENDING_CREATE",
	"LINKED",
}

// ContactStatusValues returns the values of ContactStatus this client knows.
func ContactStatusValues() []ContactStatus {
	return append([]ContactStatus(nil), rtrContactStatusValues...)
}

func (v *ContactStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactStatus) IsValid() bool {
	for _, existing := range rtrContactStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactStatus) Ptr() *ContactStatus {
	return &v
}
