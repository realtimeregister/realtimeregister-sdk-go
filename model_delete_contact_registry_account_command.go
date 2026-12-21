// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DeleteContactRegistryAccountCommand The command of a registry-contact delete process.
type DeleteContactRegistryAccountCommand struct {
	Registry                 string `json:"registry"`
	RegistryAccount          string `json:"registryAccount"`
	RegistryAccountContactID string `json:"registryAccountContactId"`
}

type _DeleteContactRegistryAccountCommand DeleteContactRegistryAccountCommand

// NewDeleteContactRegistryAccountCommand returns a DeleteContactRegistryAccountCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDeleteContactRegistryAccountCommand(registry string, registryAccount string, registryAccountContactID string) *DeleteContactRegistryAccountCommand {
	this := DeleteContactRegistryAccountCommand{}
	this.Registry = registry
	this.RegistryAccount = registryAccount
	this.RegistryAccountContactID = registryAccountContactID
	return &this
}

// GetRegistry returns the Registry field value
func (o *DeleteContactRegistryAccountCommand) GetRegistry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registry
}

// GetRegistryAccount returns the RegistryAccount field value
func (o *DeleteContactRegistryAccountCommand) GetRegistryAccount() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegistryAccount
}

// GetRegistryAccountContactID returns the RegistryAccountContactID field value
func (o *DeleteContactRegistryAccountCommand) GetRegistryAccountContactID() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegistryAccountContactID
}

func (o DeleteContactRegistryAccountCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DeleteContactRegistryAccountCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["registry"] = o.Registry
	toSerialize["registryAccount"] = o.RegistryAccount
	toSerialize["registryAccountContactId"] = o.RegistryAccountContactID
	return toSerialize, nil
}

func (o *DeleteContactRegistryAccountCommand) UnmarshalJSON(data []byte) (err error) {
	varDeleteContactRegistryAccountCommand := _DeleteContactRegistryAccountCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDeleteContactRegistryAccountCommand)

	if err != nil {
		return err
	}

	*o = DeleteContactRegistryAccountCommand(varDeleteContactRegistryAccountCommand)

	return err
}
