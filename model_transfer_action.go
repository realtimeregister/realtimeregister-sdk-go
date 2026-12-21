// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// TransferAction is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type TransferAction string

// The values of TransferAction.
const (
	TransferActionApprove TransferAction = "approve"
	TransferActionReject  TransferAction = "reject"
)

// rtrTransferActionValues are the values of TransferAction, in the order the api lists them.
var rtrTransferActionValues = []TransferAction{
	"approve",
	"reject",
}

// TransferActionValues returns the values of TransferAction this client knows.
func TransferActionValues() []TransferAction {
	return append([]TransferAction(nil), rtrTransferActionValues...)
}

func (v *TransferAction) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("TransferAction: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = TransferAction(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v TransferAction) IsValid() bool {
	for _, existing := range rtrTransferActionValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v TransferAction) Ptr() *TransferAction {
	return &v
}
