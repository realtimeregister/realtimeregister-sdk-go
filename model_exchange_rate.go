// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ExchangeRate Exchange rates for converting to a currency
type ExchangeRate struct {
	// The currency the rates convert to
	Currency string `json:"currency"`
	// Exchange rates, map of currency and rate
	Exchangerates map[string]float32 `json:"exchangerates,omitempty"`
}

type _ExchangeRate ExchangeRate

// NewExchangeRate returns a ExchangeRate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewExchangeRate(currency string) *ExchangeRate {
	this := ExchangeRate{}
	this.Currency = currency
	return &this
}

// GetCurrency returns the Currency field value
func (o *ExchangeRate) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetExchangerates returns the Exchangerates field value if set, zero value otherwise.
func (o *ExchangeRate) GetExchangerates() map[string]float32 {
	if o == nil || isNil(o.Exchangerates) {
		var ret map[string]float32
		return ret
	}
	return o.Exchangerates
}

func (o ExchangeRate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ExchangeRate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["currency"] = o.Currency
	if !isNil(o.Exchangerates) {
		toSerialize["exchangerates"] = o.Exchangerates
	}
	return toSerialize, nil
}

func (o *ExchangeRate) UnmarshalJSON(data []byte) (err error) {
	varExchangeRate := _ExchangeRate{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varExchangeRate)

	if err != nil {
		return err
	}

	*o = ExchangeRate(varExchangeRate)

	return err
}
