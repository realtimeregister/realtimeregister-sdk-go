// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateHostCommand Command to create a host.
type CreateHostCommand struct {
	// Host addresses
	Addresses []HostAddress `json:"addresses"`
}

type _CreateHostCommand CreateHostCommand

// NewCreateHostCommand returns a CreateHostCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateHostCommand(addresses []HostAddress) *CreateHostCommand {
	this := CreateHostCommand{}
	this.Addresses = addresses
	return &this
}

// GetAddresses returns the Addresses field value
func (o *CreateHostCommand) GetAddresses() []HostAddress {
	if o == nil {
		var ret []HostAddress
		return ret
	}

	return o.Addresses
}

// SetAddresses sets field value
func (o *CreateHostCommand) SetAddresses(v []HostAddress) {
	o.Addresses = v
}

func (o CreateHostCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateHostCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["addresses"] = o.Addresses
	return toSerialize, nil
}

func (o *CreateHostCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateHostCommand := _CreateHostCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateHostCommand)

	if err != nil {
		return err
	}

	*o = CreateHostCommand(varCreateHostCommand)

	return err
}
