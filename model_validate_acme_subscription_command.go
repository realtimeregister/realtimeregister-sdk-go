// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ValidateACMESubscriptionCommand The command of a acme validate process.
type ValidateACMESubscriptionCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
}

// NewValidateACMESubscriptionCommand returns a ValidateACMESubscriptionCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidateACMESubscriptionCommand() *ValidateACMESubscriptionCommand {
	this := ValidateACMESubscriptionCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *ValidateACMESubscriptionCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

func (o ValidateACMESubscriptionCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidateACMESubscriptionCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	return toSerialize, nil
}
