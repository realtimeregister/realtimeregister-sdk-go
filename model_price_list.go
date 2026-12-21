// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// PriceList A topical list of prices for all products applicable for the customer
type PriceList struct {
	// A list of prices
	Prices []Price `json:"prices"`
	// A list of price changes
	PriceChanges []PriceChange `json:"priceChanges,omitempty"`
	// A list of promos
	Promos []Promo `json:"promos,omitempty"`
}

type _PriceList PriceList

// NewPriceList returns a PriceList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPriceList(prices []Price) *PriceList {
	this := PriceList{}
	this.Prices = prices
	return &this
}

// GetPrices returns the Prices field value
func (o *PriceList) GetPrices() []Price {
	if o == nil {
		var ret []Price
		return ret
	}

	return o.Prices
}

// GetPriceChanges returns the PriceChanges field value if set, zero value otherwise.
func (o *PriceList) GetPriceChanges() []PriceChange {
	if o == nil || isNil(o.PriceChanges) {
		var ret []PriceChange
		return ret
	}
	return o.PriceChanges
}

// GetPromos returns the Promos field value if set, zero value otherwise.
func (o *PriceList) GetPromos() []Promo {
	if o == nil || isNil(o.Promos) {
		var ret []Promo
		return ret
	}
	return o.Promos
}

func (o PriceList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o PriceList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["prices"] = o.Prices
	if !isNil(o.PriceChanges) {
		toSerialize["priceChanges"] = o.PriceChanges
	}
	if !isNil(o.Promos) {
		toSerialize["promos"] = o.Promos
	}
	return toSerialize, nil
}

func (o *PriceList) UnmarshalJSON(data []byte) (err error) {
	varPriceList := _PriceList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varPriceList)

	if err != nil {
		return err
	}

	*o = PriceList(varPriceList)

	return err
}
