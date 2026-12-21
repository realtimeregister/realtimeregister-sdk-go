// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ChargeCustomerCommand The command of a billing charge process.
type ChargeCustomerCommand struct {
	Customer  string                          `json:"customer"`
	Reason    string                          `json:"reason"`
	ProcessID *int64                          `json:"processId,omitempty"`
	Billables []ChargeCustomerCommandBillable `json:"billables"`
}

type _ChargeCustomerCommand ChargeCustomerCommand

// NewChargeCustomerCommand returns a ChargeCustomerCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewChargeCustomerCommand(customer string, reason string, billables []ChargeCustomerCommandBillable) *ChargeCustomerCommand {
	this := ChargeCustomerCommand{}
	this.Customer = customer
	this.Reason = reason
	this.Billables = billables
	return &this
}

// GetCustomer returns the Customer field value
func (o *ChargeCustomerCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetReason returns the Reason field value
func (o *ChargeCustomerCommand) GetReason() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Reason
}

// GetProcessID returns the ProcessID field value if set, zero value otherwise.
func (o *ChargeCustomerCommand) GetProcessID() int64 {
	if o == nil || isNil(o.ProcessID) {
		var ret int64
		return ret
	}
	return *o.ProcessID
}

// GetBillables returns the Billables field value
func (o *ChargeCustomerCommand) GetBillables() []ChargeCustomerCommandBillable {
	if o == nil {
		var ret []ChargeCustomerCommandBillable
		return ret
	}

	return o.Billables
}

func (o ChargeCustomerCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ChargeCustomerCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["reason"] = o.Reason
	if !isNil(o.ProcessID) {
		toSerialize["processId"] = o.ProcessID
	}
	toSerialize["billables"] = o.Billables
	return toSerialize, nil
}

func (o *ChargeCustomerCommand) UnmarshalJSON(data []byte) (err error) {
	varChargeCustomerCommand := _ChargeCustomerCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varChargeCustomerCommand)

	if err != nil {
		return err
	}

	*o = ChargeCustomerCommand(varChargeCustomerCommand)

	return err
}
