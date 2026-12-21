// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateDepositCommand The command of a billing deposit process.
type CreateDepositCommand struct {
	Customer string `json:"customer"`
	// The amount to deposit, in cents
	Amount          int64         `json:"amount"`
	Currency        string        `json:"currency"`
	Method          PaymentMethod `json:"method"`
	Reference       *string       `json:"reference,omitempty"`
	UserIP          *string       `json:"userIp,omitempty"`
	PaymentCurrency *string       `json:"paymentCurrency,omitempty"`
}

type _CreateDepositCommand CreateDepositCommand

// NewCreateDepositCommand returns a CreateDepositCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateDepositCommand(customer string, amount int64, currency string, method PaymentMethod) *CreateDepositCommand {
	this := CreateDepositCommand{}
	this.Customer = customer
	this.Amount = amount
	this.Currency = currency
	this.Method = method
	return &this
}

// GetCustomer returns the Customer field value
func (o *CreateDepositCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetAmount returns the Amount field value
func (o *CreateDepositCommand) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

// GetCurrency returns the Currency field value
func (o *CreateDepositCommand) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetMethod returns the Method field value
func (o *CreateDepositCommand) GetMethod() PaymentMethod {
	if o == nil {
		var ret PaymentMethod
		return ret
	}

	return o.Method
}

// GetReference returns the Reference field value if set, zero value otherwise.
func (o *CreateDepositCommand) GetReference() string {
	if o == nil || isNil(o.Reference) {
		var ret string
		return ret
	}
	return *o.Reference
}

// GetUserIP returns the UserIP field value if set, zero value otherwise.
func (o *CreateDepositCommand) GetUserIP() string {
	if o == nil || isNil(o.UserIP) {
		var ret string
		return ret
	}
	return *o.UserIP
}

// GetPaymentCurrency returns the PaymentCurrency field value if set, zero value otherwise.
func (o *CreateDepositCommand) GetPaymentCurrency() string {
	if o == nil || isNil(o.PaymentCurrency) {
		var ret string
		return ret
	}
	return *o.PaymentCurrency
}

func (o CreateDepositCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateDepositCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["amount"] = o.Amount
	toSerialize["currency"] = o.Currency
	toSerialize["method"] = o.Method
	if !isNil(o.Reference) {
		toSerialize["reference"] = o.Reference
	}
	if !isNil(o.UserIP) {
		toSerialize["userIp"] = o.UserIP
	}
	if !isNil(o.PaymentCurrency) {
		toSerialize["paymentCurrency"] = o.PaymentCurrency
	}
	return toSerialize, nil
}

func (o *CreateDepositCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateDepositCommand := _CreateDepositCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateDepositCommand)

	if err != nil {
		return err
	}

	*o = CreateDepositCommand(varCreateDepositCommand)

	return err
}
