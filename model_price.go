// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Price A price for a product action
type Price struct {
	// The product
	Product string `json:"product"`
	// The action
	Action string `json:"action"`
	// The currency for the product
	Currency string `json:"currency"`
	// The price for the action for the product, in cents
	Price int64 `json:"price"`
}

type _Price Price

// NewPrice returns a Price with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPrice(product string, action string, currency string, price int64) *Price {
	this := Price{}
	this.Product = product
	this.Action = action
	this.Currency = currency
	this.Price = price
	return &this
}

// GetProduct returns the Product field value
func (o *Price) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *Price) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetCurrency returns the Currency field value
func (o *Price) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetPrice returns the Price field value
func (o *Price) GetPrice() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Price
}

func (o Price) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Price) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["currency"] = o.Currency
	toSerialize["price"] = o.Price
	return toSerialize, nil
}

func (o *Price) UnmarshalJSON(data []byte) (err error) {
	varPrice := _Price{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varPrice)

	if err != nil {
		return err
	}

	*o = Price(varPrice)

	return err
}
