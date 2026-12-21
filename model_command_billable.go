// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CommandBillable A billable item associated with a command.
type CommandBillable struct {
	// The product
	Product string `json:"product"`
	// The action
	Action BillableAction `json:"action"`
	// The maximum quantity, default 1
	Quantity *int32 `json:"quantity,omitempty"`
}

type _CommandBillable CommandBillable

// NewCommandBillable returns a CommandBillable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCommandBillable(product string, action BillableAction) *CommandBillable {
	this := CommandBillable{}
	this.Product = product
	this.Action = action
	return &this
}

// GetProduct returns the Product field value
func (o *CommandBillable) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// SetProduct sets field value
func (o *CommandBillable) SetProduct(v string) {
	o.Product = v
}

// GetAction returns the Action field value
func (o *CommandBillable) GetAction() BillableAction {
	if o == nil {
		var ret BillableAction
		return ret
	}

	return o.Action
}

// SetAction sets field value
func (o *CommandBillable) SetAction(v BillableAction) {
	o.Action = v
}

// GetQuantity returns the Quantity field value if set, zero value otherwise.
func (o *CommandBillable) GetQuantity() int32 {
	if o == nil || isNil(o.Quantity) {
		var ret int32
		return ret
	}
	return *o.Quantity
}

// SetQuantity sets the Quantity field.
func (o *CommandBillable) SetQuantity(v int32) {
	o.Quantity = &v
}

func (o CommandBillable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CommandBillable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	if !isNil(o.Quantity) {
		toSerialize["quantity"] = o.Quantity
	}
	return toSerialize, nil
}

func (o *CommandBillable) UnmarshalJSON(data []byte) (err error) {
	varCommandBillable := _CommandBillable{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCommandBillable)

	if err != nil {
		return err
	}

	*o = CommandBillable(varCommandBillable)

	return err
}
