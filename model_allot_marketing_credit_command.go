// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// AllotMarketingCreditCommand The command of a billing allotmarketingcredit process.
type AllotMarketingCreditCommand struct {
	Currency string `json:"currency"`
	// The marketing credit to allot, in cents
	Amount      int64   `json:"amount"`
	Description *string `json:"description,omitempty"`
}

type _AllotMarketingCreditCommand AllotMarketingCreditCommand

// NewAllotMarketingCreditCommand returns a AllotMarketingCreditCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAllotMarketingCreditCommand(currency string, amount int64) *AllotMarketingCreditCommand {
	this := AllotMarketingCreditCommand{}
	this.Currency = currency
	this.Amount = amount
	return &this
}

// GetCurrency returns the Currency field value
func (o *AllotMarketingCreditCommand) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetAmount returns the Amount field value
func (o *AllotMarketingCreditCommand) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AllotMarketingCreditCommand) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

func (o AllotMarketingCreditCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AllotMarketingCreditCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["currency"] = o.Currency
	toSerialize["amount"] = o.Amount
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	return toSerialize, nil
}

func (o *AllotMarketingCreditCommand) UnmarshalJSON(data []byte) (err error) {
	varAllotMarketingCreditCommand := _AllotMarketingCreditCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAllotMarketingCreditCommand)

	if err != nil {
		return err
	}

	*o = AllotMarketingCreditCommand(varAllotMarketingCreditCommand)

	return err
}
