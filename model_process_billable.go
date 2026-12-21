// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ProcessBillable A billable item produced by a process.
type ProcessBillable struct {
	// The product that was billed
	Product string `json:"product"`
	// The action that was billed
	Action string `json:"action"`
	// The quantity that was billed
	Quantity int32 `json:"quantity"`
	// The provider the billable belongs to
	ProviderName *string `json:"providerName,omitempty"`
}

type _ProcessBillable ProcessBillable

// NewProcessBillable returns a ProcessBillable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProcessBillable(product string, action string, quantity int32) *ProcessBillable {
	this := ProcessBillable{}
	this.Product = product
	this.Action = action
	this.Quantity = quantity
	return &this
}

// GetProduct returns the Product field value
func (o *ProcessBillable) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *ProcessBillable) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetQuantity returns the Quantity field value
func (o *ProcessBillable) GetQuantity() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Quantity
}

// GetProviderName returns the ProviderName field value if set, zero value otherwise.
func (o *ProcessBillable) GetProviderName() string {
	if o == nil || isNil(o.ProviderName) {
		var ret string
		return ret
	}
	return *o.ProviderName
}

func (o ProcessBillable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProcessBillable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["quantity"] = o.Quantity
	if !isNil(o.ProviderName) {
		toSerialize["providerName"] = o.ProviderName
	}
	return toSerialize, nil
}

func (o *ProcessBillable) UnmarshalJSON(data []byte) (err error) {
	varProcessBillable := _ProcessBillable{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProcessBillable)

	if err != nil {
		return err
	}

	*o = ProcessBillable(varProcessBillable)

	return err
}
