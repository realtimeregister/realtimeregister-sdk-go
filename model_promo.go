// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Promo A price promotion
type Promo struct {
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
	// The end date of the promo
	EndDate time.Time `json:"endDate"`
	// Whether or not the promo is active for your account. If not, see the portal for requirements to participate in the promo.
	Active bool `json:"active"`
}

type _Promo Promo

// NewPromo returns a Promo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPromo(product string, action string, currency string, price int64, fromDate time.Time, endDate time.Time, active bool) *Promo {
	this := Promo{}
	this.Product = product
	this.Action = action
	this.Currency = currency
	this.Price = price
	this.FromDate = fromDate
	this.EndDate = endDate
	this.Active = active
	return &this
}

// GetProduct returns the Product field value
func (o *Promo) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetAction returns the Action field value
func (o *Promo) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetCurrency returns the Currency field value
func (o *Promo) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetPrice returns the Price field value
func (o *Promo) GetPrice() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Price
}

// GetFromDate returns the FromDate field value
func (o *Promo) GetFromDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.FromDate
}

// GetEndDate returns the EndDate field value
func (o *Promo) GetEndDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.EndDate
}

// GetActive returns the Active field value
func (o *Promo) GetActive() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Active
}

func (o Promo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Promo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["action"] = o.Action
	toSerialize["currency"] = o.Currency
	toSerialize["price"] = o.Price
	toSerialize["fromDate"] = o.FromDate
	toSerialize["endDate"] = o.EndDate
	toSerialize["active"] = o.Active
	return toSerialize, nil
}

func (o *Promo) UnmarshalJSON(data []byte) (err error) {
	varPromo := _Promo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varPromo)

	if err != nil {
		return err
	}

	*o = Promo(varPromo)

	return err
}
