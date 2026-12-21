// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// TransactionBillable A product billed in a transaction
type TransactionBillable struct {
	// The amount charged for this product, in cents
	Amount int64 `json:"amount"`
	// The product
	Product string `json:"product"`
	// The action
	Action string `json:"action"`
	// The quantity charged
	Quantity int32 `json:"quantity"`
	// The provider name
	ProviderName string `json:"providerName"`
	// A description of the billable
	Description *string `json:"description,omitempty"`
}

type _TransactionBillable TransactionBillable

// NewTransactionBillable returns a TransactionBillable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTransactionBillable(amount int64, product string, action string, quantity int32, providerName string) *TransactionBillable {
	this := TransactionBillable{}
	this.Amount = amount
	this.Product = product
	this.Action = action
	this.Quantity = quantity
	this.ProviderName = providerName
	return &this
}

// GetAmount returns the Amount field value
func (o *TransactionBillable) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

// GetProduct returns the Product field value
func (o *TransactionBillable) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *TransactionBillable) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetQuantity returns the Quantity field value
func (o *TransactionBillable) GetQuantity() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Quantity
}

// GetProviderName returns the ProviderName field value
func (o *TransactionBillable) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *TransactionBillable) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

func (o TransactionBillable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TransactionBillable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["amount"] = o.Amount
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["quantity"] = o.Quantity
	toSerialize["providerName"] = o.ProviderName
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	return toSerialize, nil
}

func (o *TransactionBillable) UnmarshalJSON(data []byte) (err error) {
	varTransactionBillable := _TransactionBillable{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varTransactionBillable)

	if err != nil {
		return err
	}

	*o = TransactionBillable(varTransactionBillable)

	return err
}
