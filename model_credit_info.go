// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreditInfo The available credits of the customer account
type CreditInfo struct {
	// The currency accounts of the customer
	Accounts []CreditInfoAccount `json:"accounts"`
}

type _CreditInfo CreditInfo

// NewCreditInfo returns a CreditInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreditInfo(accounts []CreditInfoAccount) *CreditInfo {
	this := CreditInfo{}
	this.Accounts = accounts
	return &this
}

// GetAccounts returns the Accounts field value
func (o *CreditInfo) GetAccounts() []CreditInfoAccount {
	if o == nil {
		var ret []CreditInfoAccount
		return ret
	}

	return o.Accounts
}

func (o CreditInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreditInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["accounts"] = o.Accounts
	return toSerialize, nil
}

func (o *CreditInfo) UnmarshalJSON(data []byte) (err error) {
	varCreditInfo := _CreditInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreditInfo)

	if err != nil {
		return err
	}

	*o = CreditInfo(varCreditInfo)

	return err
}
