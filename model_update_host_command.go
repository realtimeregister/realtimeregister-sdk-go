// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UpdateHostCommand Command to update a host.
type UpdateHostCommand struct {
	// Host addresses
	Addresses []HostAddress `json:"addresses"`
}

type _UpdateHostCommand UpdateHostCommand

// NewUpdateHostCommand returns a UpdateHostCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateHostCommand(addresses []HostAddress) *UpdateHostCommand {
	this := UpdateHostCommand{}
	this.Addresses = addresses
	return &this
}

// GetAddresses returns the Addresses field value
func (o *UpdateHostCommand) GetAddresses() []HostAddress {
	if o == nil {
		var ret []HostAddress
		return ret
	}

	return o.Addresses
}

// SetAddresses sets field value
func (o *UpdateHostCommand) SetAddresses(v []HostAddress) {
	o.Addresses = v
}

func (o UpdateHostCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateHostCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["addresses"] = o.Addresses
	return toSerialize, nil
}

func (o *UpdateHostCommand) UnmarshalJSON(data []byte) (err error) {
	varUpdateHostCommand := _UpdateHostCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varUpdateHostCommand)

	if err != nil {
		return err
	}

	*o = UpdateHostCommand(varUpdateHostCommand)

	return err
}
