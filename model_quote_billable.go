// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// QuoteBillable A billable line item in a price quote.
type QuoteBillable struct {
	// The action
	Action BillableAction `json:"action"`
	// The product
	Product string `json:"product"`
	// The quantity charged
	Quantity int32 `json:"quantity"`
	// The amount charged for this product, in cents
	Amount int64 `json:"amount"`
	// Whether the product is refundable
	Refundable bool `json:"refundable"`
	// The total amount charged (quantity * amount), in cents
	Total int64 `json:"total"`
}

type _QuoteBillable QuoteBillable

// NewQuoteBillable returns a QuoteBillable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewQuoteBillable(action BillableAction, product string, quantity int32, amount int64, refundable bool, total int64) *QuoteBillable {
	this := QuoteBillable{}
	this.Action = action
	this.Product = product
	this.Quantity = quantity
	this.Amount = amount
	this.Refundable = refundable
	this.Total = total
	return &this
}

// GetAction returns the Action field value
func (o *QuoteBillable) GetAction() BillableAction {
	if o == nil {
		var ret BillableAction
		return ret
	}

	return o.Action
}

// GetProduct returns the Product field value
func (o *QuoteBillable) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetQuantity returns the Quantity field value
func (o *QuoteBillable) GetQuantity() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Quantity
}

// GetAmount returns the Amount field value
func (o *QuoteBillable) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

// GetRefundable returns the Refundable field value
func (o *QuoteBillable) GetRefundable() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Refundable
}

// GetTotal returns the Total field value
func (o *QuoteBillable) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Total
}

func (o QuoteBillable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QuoteBillable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["action"] = o.Action
	toSerialize["product"] = o.Product
	toSerialize["quantity"] = o.Quantity
	toSerialize["amount"] = o.Amount
	toSerialize["refundable"] = o.Refundable
	toSerialize["total"] = o.Total
	return toSerialize, nil
}

func (o *QuoteBillable) UnmarshalJSON(data []byte) (err error) {
	varQuoteBillable := _QuoteBillable{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varQuoteBillable)

	if err != nil {
		return err
	}

	*o = QuoteBillable(varQuoteBillable)

	return err
}
