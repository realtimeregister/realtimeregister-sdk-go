// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SetCustomerMinimumDepositAmountCommand The command of a billing minimumDepositAmount process.
type SetCustomerMinimumDepositAmountCommand struct {
	// The minimum deposit amount, in cents
	Amount int64 `json:"amount"`
}

type _SetCustomerMinimumDepositAmountCommand SetCustomerMinimumDepositAmountCommand

// NewSetCustomerMinimumDepositAmountCommand returns a SetCustomerMinimumDepositAmountCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSetCustomerMinimumDepositAmountCommand(amount int64) *SetCustomerMinimumDepositAmountCommand {
	this := SetCustomerMinimumDepositAmountCommand{}
	this.Amount = amount
	return &this
}

// GetAmount returns the Amount field value
func (o *SetCustomerMinimumDepositAmountCommand) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

func (o SetCustomerMinimumDepositAmountCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetCustomerMinimumDepositAmountCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["amount"] = o.Amount
	return toSerialize, nil
}

func (o *SetCustomerMinimumDepositAmountCommand) UnmarshalJSON(data []byte) (err error) {
	varSetCustomerMinimumDepositAmountCommand := _SetCustomerMinimumDepositAmountCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSetCustomerMinimumDepositAmountCommand)

	if err != nil {
		return err
	}

	*o = SetCustomerMinimumDepositAmountCommand(varSetCustomerMinimumDepositAmountCommand)

	return err
}
