// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreditInfoAccount The credit for one currency account
type CreditInfoAccount struct {
	// The currency
	Currency string `json:"currency"`
	// The balance in the specified currency account, in cents
	Balance int64 `json:"balance"`
	// The reservation in the specified currency account, in cents. This corresponds to funds reserved for in-process transactions
	Reservation int64 `json:"reservation"`
	// The locked funds in the specified currency, in cents. This will get credited to the customers account when it gets approved by the authorised person
	Locked int64 `json:"locked"`
	// Whether this is the primary currency account
	Primary *bool `json:"primary,omitempty"`
}

type _CreditInfoAccount CreditInfoAccount

// NewCreditInfoAccount returns a CreditInfoAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreditInfoAccount(currency string, balance int64, reservation int64, locked int64) *CreditInfoAccount {
	this := CreditInfoAccount{}
	this.Currency = currency
	this.Balance = balance
	this.Reservation = reservation
	this.Locked = locked
	return &this
}

// GetCurrency returns the Currency field value
func (o *CreditInfoAccount) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetBalance returns the Balance field value
func (o *CreditInfoAccount) GetBalance() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Balance
}

// GetReservation returns the Reservation field value
func (o *CreditInfoAccount) GetReservation() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Reservation
}

// GetLocked returns the Locked field value
func (o *CreditInfoAccount) GetLocked() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Locked
}

// GetPrimary returns the Primary field value if set, zero value otherwise.
func (o *CreditInfoAccount) GetPrimary() bool {
	if o == nil || isNil(o.Primary) {
		var ret bool
		return ret
	}
	return *o.Primary
}

func (o CreditInfoAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreditInfoAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["currency"] = o.Currency
	toSerialize["balance"] = o.Balance
	toSerialize["reservation"] = o.Reservation
	toSerialize["locked"] = o.Locked
	if !isNil(o.Primary) {
		toSerialize["primary"] = o.Primary
	}
	return toSerialize, nil
}

func (o *CreditInfoAccount) UnmarshalJSON(data []byte) (err error) {
	varCreditInfoAccount := _CreditInfoAccount{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreditInfoAccount)

	if err != nil {
		return err
	}

	*o = CreditInfoAccount(varCreditInfoAccount)

	return err
}
