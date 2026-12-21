// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateHmacKeyCommand The command of a customer createhmackey process.
type CreateHmacKeyCommand struct {
	Customer string `json:"customer"`
}

type _CreateHmacKeyCommand CreateHmacKeyCommand

// NewCreateHmacKeyCommand returns a CreateHmacKeyCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateHmacKeyCommand(customer string) *CreateHmacKeyCommand {
	this := CreateHmacKeyCommand{}
	this.Customer = customer
	return &this
}

// GetCustomer returns the Customer field value
func (o *CreateHmacKeyCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

func (o CreateHmacKeyCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateHmacKeyCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	return toSerialize, nil
}

func (o *CreateHmacKeyCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateHmacKeyCommand := _CreateHmacKeyCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateHmacKeyCommand)

	if err != nil {
		return err
	}

	*o = CreateHmacKeyCommand(varCreateHmacKeyCommand)

	return err
}
