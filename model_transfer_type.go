// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// TransferType is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type TransferType string

// The values of TransferType.
const (
	TransferTypeIn          TransferType = "IN"
	TransferTypeInInternal  TransferType = "IN_INTERNAL"
	TransferTypeOut         TransferType = "OUT"
	TransferTypeOutInternal TransferType = "OUT_INTERNAL"
	TransferTypeOutPush     TransferType = "OUT_PUSH"
)

// rtrTransferTypeValues are the values of TransferType, in the order the api lists them.
var rtrTransferTypeValues = []TransferType{
	"IN",
	"IN_INTERNAL",
	"OUT",
	"OUT_INTERNAL",
	"OUT_PUSH",
}

// TransferTypeValues returns the values of TransferType this client knows.
func TransferTypeValues() []TransferType {
	return append([]TransferType(nil), rtrTransferTypeValues...)
}

func (v *TransferType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("TransferType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = TransferType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v TransferType) IsValid() bool {
	for _, existing := range rtrTransferTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v TransferType) Ptr() *TransferType {
	return &v
}
