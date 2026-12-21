// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// PriceChange An upcoming price change
type PriceChange struct {
	// The product
	Product string `json:"product"`
	// The action
	Action string `json:"action"`
	// The currency for the product
	Currency string `json:"currency"`
	// The price for the action for the product, in cents
	Price int64 `json:"price"`
	// The effective date of the price change
	FromDate time.Time `json:"fromDate"`
}

type _PriceChange PriceChange

// NewPriceChange returns a PriceChange with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPriceChange(product string, action string, currency string, price int64, fromDate time.Time) *PriceChange {
	this := PriceChange{}
	this.Product = product
	this.Action = action
	this.Currency = currency
	this.Price = price
	this.FromDate = fromDate
	return &this
}

// GetProduct returns the Product field value
func (o *PriceChange) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *PriceChange) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetCurrency returns the Currency field value
func (o *PriceChange) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetPrice returns the Price field value
func (o *PriceChange) GetPrice() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Price
}

// GetFromDate returns the FromDate field value
func (o *PriceChange) GetFromDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.FromDate
}

func (o PriceChange) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o PriceChange) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["currency"] = o.Currency
	toSerialize["price"] = o.Price
	toSerialize["fromDate"] = o.FromDate
	return toSerialize, nil
}

func (o *PriceChange) UnmarshalJSON(data []byte) (err error) {
	varPriceChange := _PriceChange{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varPriceChange)

	if err != nil {
		return err
	}

	*o = PriceChange(varPriceChange)

	return err
}
