// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ChargeCustomerCommandBillable is a model of the api.
type ChargeCustomerCommandBillable struct {
	Product      string `json:"product"`
	Action       string `json:"action"`
	ProviderName string `json:"providerName"`
	Quantity     int32  `json:"quantity"`
	// Forces the price of the billable, in cents
	Price    *int64  `json:"price,omitempty"`
	Currency *string `json:"currency,omitempty"`
}

type _ChargeCustomerCommandBillable ChargeCustomerCommandBillable

// NewChargeCustomerCommandBillable returns a ChargeCustomerCommandBillable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewChargeCustomerCommandBillable(product string, action string, providerName string, quantity int32) *ChargeCustomerCommandBillable {
	this := ChargeCustomerCommandBillable{}
	this.Product = product
	this.Action = action
	this.ProviderName = providerName
	this.Quantity = quantity
	return &this
}

// GetProduct returns the Product field value
func (o *ChargeCustomerCommandBillable) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *ChargeCustomerCommandBillable) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetProviderName returns the ProviderName field value
func (o *ChargeCustomerCommandBillable) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetQuantity returns the Quantity field value
func (o *ChargeCustomerCommandBillable) GetQuantity() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Quantity
}

// GetPrice returns the Price field value if set, zero value otherwise.
func (o *ChargeCustomerCommandBillable) GetPrice() int64 {
	if o == nil || isNil(o.Price) {
		var ret int64
		return ret
	}
	return *o.Price
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *ChargeCustomerCommandBillable) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

func (o ChargeCustomerCommandBillable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ChargeCustomerCommandBillable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["providerName"] = o.ProviderName
	toSerialize["quantity"] = o.Quantity
	if !isNil(o.Price) {
		toSerialize["price"] = o.Price
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	return toSerialize, nil
}

func (o *ChargeCustomerCommandBillable) UnmarshalJSON(data []byte) (err error) {
	varChargeCustomerCommandBillable := _ChargeCustomerCommandBillable{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varChargeCustomerCommandBillable)

	if err != nil {
		return err
	}

	*o = ChargeCustomerCommandBillable(varChargeCustomerCommandBillable)

	return err
}
