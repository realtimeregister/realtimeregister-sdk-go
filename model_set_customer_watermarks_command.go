// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SetCustomerWatermarksCommand The command of a billing watermarks process.
type SetCustomerWatermarksCommand struct {
	Watermarks []int64 `json:"watermarks,omitempty"`
}

// NewSetCustomerWatermarksCommand returns a SetCustomerWatermarksCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSetCustomerWatermarksCommand() *SetCustomerWatermarksCommand {
	this := SetCustomerWatermarksCommand{}
	return &this
}

// GetWatermarks returns the Watermarks field value if set, zero value otherwise.
func (o *SetCustomerWatermarksCommand) GetWatermarks() []int64 {
	if o == nil || isNil(o.Watermarks) {
		var ret []int64
		return ret
	}
	return o.Watermarks
}

func (o SetCustomerWatermarksCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetCustomerWatermarksCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Watermarks) {
		toSerialize["watermarks"] = o.Watermarks
	}
	return toSerialize, nil
}
