// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreditPaymentCommand The command of a billing credit process.
type CreditPaymentCommand struct {
	Reason     string `json:"reason"`
	Chargeback *bool  `json:"chargeback,omitempty"`
	// The amount to credit, in cents
	Amount *int64 `json:"amount,omitempty"`
	// The costs of the credit, in cents
	Costs                *int64 `json:"costs,omitempty"`
	AllowNegativeBalance *bool  `json:"allowNegativeBalance,omitempty"`
}

type _CreditPaymentCommand CreditPaymentCommand

// NewCreditPaymentCommand returns a CreditPaymentCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreditPaymentCommand(reason string) *CreditPaymentCommand {
	this := CreditPaymentCommand{}
	this.Reason = reason
	return &this
}

// GetReason returns the Reason field value
func (o *CreditPaymentCommand) GetReason() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Reason
}

// GetChargeback returns the Chargeback field value if set, zero value otherwise.
func (o *CreditPaymentCommand) GetChargeback() bool {
	if o == nil || isNil(o.Chargeback) {
		var ret bool
		return ret
	}
	return *o.Chargeback
}

// GetAmount returns the Amount field value if set, zero value otherwise.
func (o *CreditPaymentCommand) GetAmount() int64 {
	if o == nil || isNil(o.Amount) {
		var ret int64
		return ret
	}
	return *o.Amount
}

// GetCosts returns the Costs field value if set, zero value otherwise.
func (o *CreditPaymentCommand) GetCosts() int64 {
	if o == nil || isNil(o.Costs) {
		var ret int64
		return ret
	}
	return *o.Costs
}

// GetAllowNegativeBalance returns the AllowNegativeBalance field value if set, zero value otherwise.
func (o *CreditPaymentCommand) GetAllowNegativeBalance() bool {
	if o == nil || isNil(o.AllowNegativeBalance) {
		var ret bool
		return ret
	}
	return *o.AllowNegativeBalance
}

func (o CreditPaymentCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreditPaymentCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["reason"] = o.Reason
	if !isNil(o.Chargeback) {
		toSerialize["chargeback"] = o.Chargeback
	}
	if !isNil(o.Amount) {
		toSerialize["amount"] = o.Amount
	}
	if !isNil(o.Costs) {
		toSerialize["costs"] = o.Costs
	}
	if !isNil(o.AllowNegativeBalance) {
		toSerialize["allowNegativeBalance"] = o.AllowNegativeBalance
	}
	return toSerialize, nil
}

func (o *CreditPaymentCommand) UnmarshalJSON(data []byte) (err error) {
	varCreditPaymentCommand := _CreditPaymentCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreditPaymentCommand)

	if err != nil {
		return err
	}

	*o = CreditPaymentCommand(varCreditPaymentCommand)

	return err
}
