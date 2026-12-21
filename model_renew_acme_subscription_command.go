// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// RenewACMESubscriptionCommand Command to renew an ACME subscription.
type RenewACMESubscriptionCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The validity period of the subscription in months
	Period int32 `json:"period"`
}

type _RenewACMESubscriptionCommand RenewACMESubscriptionCommand

// NewRenewACMESubscriptionCommand returns a RenewACMESubscriptionCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRenewACMESubscriptionCommand(period int32) *RenewACMESubscriptionCommand {
	this := RenewACMESubscriptionCommand{}
	this.Period = period
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *RenewACMESubscriptionCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *RenewACMESubscriptionCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetPeriod returns the Period field value
func (o *RenewACMESubscriptionCommand) GetPeriod() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Period
}

// SetPeriod sets field value
func (o *RenewACMESubscriptionCommand) SetPeriod(v int32) {
	o.Period = v
}

func (o RenewACMESubscriptionCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RenewACMESubscriptionCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	toSerialize["period"] = o.Period
	return toSerialize, nil
}

func (o *RenewACMESubscriptionCommand) UnmarshalJSON(data []byte) (err error) {
	varRenewACMESubscriptionCommand := _RenewACMESubscriptionCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRenewACMESubscriptionCommand)

	if err != nil {
		return err
	}

	*o = RenewACMESubscriptionCommand(varRenewACMESubscriptionCommand)

	return err
}
