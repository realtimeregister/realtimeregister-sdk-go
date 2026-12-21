// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SetNegativeBalanceCommand The command of a billing negativeBalance process.
type SetNegativeBalanceCommand struct {
	// The minimum markup on a negative balance, in cents
	MinimumMarkup int64 `json:"minimumMarkup"`
	// The negative balance limit, in cents
	Limit int64 `json:"limit"`
	// The soft negative balance limit, in cents
	SoftLimit   int64              `json:"softLimit"`
	AccountLock int32              `json:"accountLock"`
	Currency    string             `json:"currency"`
	Markup      map[string]float32 `json:"markup"`
}

type _SetNegativeBalanceCommand SetNegativeBalanceCommand

// NewSetNegativeBalanceCommand returns a SetNegativeBalanceCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSetNegativeBalanceCommand(minimumMarkup int64, limit int64, softLimit int64, accountLock int32, currency string, markup map[string]float32) *SetNegativeBalanceCommand {
	this := SetNegativeBalanceCommand{}
	this.MinimumMarkup = minimumMarkup
	this.Limit = limit
	this.SoftLimit = softLimit
	this.AccountLock = accountLock
	this.Currency = currency
	this.Markup = markup
	return &this
}

// GetMinimumMarkup returns the MinimumMarkup field value
func (o *SetNegativeBalanceCommand) GetMinimumMarkup() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.MinimumMarkup
}

// GetLimit returns the Limit field value
func (o *SetNegativeBalanceCommand) GetLimit() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Limit
}

// GetSoftLimit returns the SoftLimit field value
func (o *SetNegativeBalanceCommand) GetSoftLimit() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.SoftLimit
}

// GetAccountLock returns the AccountLock field value
func (o *SetNegativeBalanceCommand) GetAccountLock() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.AccountLock
}

// GetCurrency returns the Currency field value
func (o *SetNegativeBalanceCommand) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetMarkup returns the Markup field value
func (o *SetNegativeBalanceCommand) GetMarkup() map[string]float32 {
	if o == nil {
		var ret map[string]float32
		return ret
	}

	return o.Markup
}

func (o SetNegativeBalanceCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetNegativeBalanceCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["minimumMarkup"] = o.MinimumMarkup
	toSerialize["limit"] = o.Limit
	toSerialize["softLimit"] = o.SoftLimit
	toSerialize["accountLock"] = o.AccountLock
	toSerialize["currency"] = o.Currency
	toSerialize["markup"] = o.Markup
	return toSerialize, nil
}

func (o *SetNegativeBalanceCommand) UnmarshalJSON(data []byte) (err error) {
	varSetNegativeBalanceCommand := _SetNegativeBalanceCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSetNegativeBalanceCommand)

	if err != nil {
		return err
	}

	*o = SetNegativeBalanceCommand(varSetNegativeBalanceCommand)

	return err
}
