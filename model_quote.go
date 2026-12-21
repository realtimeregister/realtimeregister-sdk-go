// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Quote A price quote.
type Quote struct {
	// The ISO 4217 alphabetic currency code, absent if the total is 0
	Currency *string `json:"currency,omitempty"`
	// The products that are charged
	Billables []QuoteBillable `json:"billables,omitempty"`
	// The total value of the quote, in cents
	Total int64 `json:"total"`
}

type _Quote Quote

// NewQuote returns a Quote with the properties the api requires, and no
// other: a property left unset is not sent.
func NewQuote(total int64) *Quote {
	this := Quote{}
	this.Total = total
	return &this
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *Quote) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *Quote) GetBillables() []QuoteBillable {
	if o == nil || isNil(o.Billables) {
		var ret []QuoteBillable
		return ret
	}
	return o.Billables
}

// GetTotal returns the Total field value
func (o *Quote) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Total
}

func (o Quote) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Quote) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	toSerialize["total"] = o.Total
	return toSerialize, nil
}

func (o *Quote) UnmarshalJSON(data []byte) (err error) {
	varQuote := _Quote{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varQuote)

	if err != nil {
		return err
	}

	*o = Quote(varQuote)

	return err
}
