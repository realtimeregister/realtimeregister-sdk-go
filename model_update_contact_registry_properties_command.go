// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UpdateContactRegistryPropertiesCommand Command to update registry-specific properties of a contact.
type UpdateContactRegistryPropertiesCommand struct {
	// Contact registry properties, map of property name and property value
	Properties map[string]string `json:"properties"`
}

type _UpdateContactRegistryPropertiesCommand UpdateContactRegistryPropertiesCommand

// NewUpdateContactRegistryPropertiesCommand returns a UpdateContactRegistryPropertiesCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateContactRegistryPropertiesCommand(properties map[string]string) *UpdateContactRegistryPropertiesCommand {
	this := UpdateContactRegistryPropertiesCommand{}
	this.Properties = properties
	return &this
}

// GetProperties returns the Properties field value
func (o *UpdateContactRegistryPropertiesCommand) GetProperties() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}

	return o.Properties
}

// SetProperties sets field value
func (o *UpdateContactRegistryPropertiesCommand) SetProperties(v map[string]string) {
	o.Properties = v
}

func (o UpdateContactRegistryPropertiesCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateContactRegistryPropertiesCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["properties"] = o.Properties
	return toSerialize, nil
}

func (o *UpdateContactRegistryPropertiesCommand) UnmarshalJSON(data []byte) (err error) {
	varUpdateContactRegistryPropertiesCommand := _UpdateContactRegistryPropertiesCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varUpdateContactRegistryPropertiesCommand)

	if err != nil {
		return err
	}

	*o = UpdateContactRegistryPropertiesCommand(varUpdateContactRegistryPropertiesCommand)

	return err
}
