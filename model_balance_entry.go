// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// BalanceEntry The balance of a registry account
type BalanceEntry struct {
	// The login name of the registry account
	LoginName *string `json:"loginName,omitempty"`
	// The provider of the registry account
	Provider *string `json:"provider,omitempty"`
	// The currency of the balance
	Currency *string `json:"currency,omitempty"`
	// The current balance, in cents
	CurrentBalance *int64 `json:"currentBalance,omitempty"`
}

// NewBalanceEntry returns a BalanceEntry with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBalanceEntry() *BalanceEntry {
	this := BalanceEntry{}
	return &this
}

// GetLoginName returns the LoginName field value if set, zero value otherwise.
func (o *BalanceEntry) GetLoginName() string {
	if o == nil || isNil(o.LoginName) {
		var ret string
		return ret
	}
	return *o.LoginName
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *BalanceEntry) GetProvider() string {
	if o == nil || isNil(o.Provider) {
		var ret string
		return ret
	}
	return *o.Provider
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *BalanceEntry) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetCurrentBalance returns the CurrentBalance field value if set, zero value otherwise.
func (o *BalanceEntry) GetCurrentBalance() int64 {
	if o == nil || isNil(o.CurrentBalance) {
		var ret int64
		return ret
	}
	return *o.CurrentBalance
}

func (o BalanceEntry) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BalanceEntry) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.LoginName) {
		toSerialize["loginName"] = o.LoginName
	}
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !isNil(o.CurrentBalance) {
		toSerialize["currentBalance"] = o.CurrentBalance
	}
	return toSerialize, nil
}
