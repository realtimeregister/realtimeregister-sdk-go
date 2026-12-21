// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateRecoveryKeysCommand The command of a user createrecoverykeys process.
type CreateRecoveryKeysCommand struct {
	Customer  string `json:"customer"`
	LoginName string `json:"loginName"`
}

type _CreateRecoveryKeysCommand CreateRecoveryKeysCommand

// NewCreateRecoveryKeysCommand returns a CreateRecoveryKeysCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateRecoveryKeysCommand(customer string, loginName string) *CreateRecoveryKeysCommand {
	this := CreateRecoveryKeysCommand{}
	this.Customer = customer
	this.LoginName = loginName
	return &this
}

// GetCustomer returns the Customer field value
func (o *CreateRecoveryKeysCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetLoginName returns the LoginName field value
func (o *CreateRecoveryKeysCommand) GetLoginName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LoginName
}

func (o CreateRecoveryKeysCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateRecoveryKeysCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["loginName"] = o.LoginName
	return toSerialize, nil
}

func (o *CreateRecoveryKeysCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateRecoveryKeysCommand := _CreateRecoveryKeysCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateRecoveryKeysCommand)

	if err != nil {
		return err
	}

	*o = CreateRecoveryKeysCommand(varCreateRecoveryKeysCommand)

	return err
}
