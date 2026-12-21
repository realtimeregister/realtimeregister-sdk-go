// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// DeleteACMESubscriptionCommand The command of a acme delete process.
type DeleteACMESubscriptionCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
}

// NewDeleteACMESubscriptionCommand returns a DeleteACMESubscriptionCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDeleteACMESubscriptionCommand() *DeleteACMESubscriptionCommand {
	this := DeleteACMESubscriptionCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *DeleteACMESubscriptionCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

func (o DeleteACMESubscriptionCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DeleteACMESubscriptionCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	return toSerialize, nil
}
