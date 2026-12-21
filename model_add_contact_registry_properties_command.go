// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// AddContactRegistryPropertiesCommand Command to add registry-specific properties to a contact.
type AddContactRegistryPropertiesCommand struct {
	// Contact registry properties, map of property name and property value
	Properties map[string]string `json:"properties"`
	// The intended usage for the contact, defaults to "REGISTRANT"
	IntendedUsage *ContactIntendedUsage `json:"intendedUsage,omitempty"`
}

type _AddContactRegistryPropertiesCommand AddContactRegistryPropertiesCommand

// NewAddContactRegistryPropertiesCommand returns a AddContactRegistryPropertiesCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAddContactRegistryPropertiesCommand(properties map[string]string) *AddContactRegistryPropertiesCommand {
	this := AddContactRegistryPropertiesCommand{}
	this.Properties = properties
	return &this
}

// GetProperties returns the Properties field value
func (o *AddContactRegistryPropertiesCommand) GetProperties() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}

	return o.Properties
}

// SetProperties sets field value
func (o *AddContactRegistryPropertiesCommand) SetProperties(v map[string]string) {
	o.Properties = v
}

// GetIntendedUsage returns the IntendedUsage field value if set, zero value otherwise.
func (o *AddContactRegistryPropertiesCommand) GetIntendedUsage() ContactIntendedUsage {
	if o == nil || isNil(o.IntendedUsage) {
		var ret ContactIntendedUsage
		return ret
	}
	return *o.IntendedUsage
}

// SetIntendedUsage sets the IntendedUsage field.
func (o *AddContactRegistryPropertiesCommand) SetIntendedUsage(v ContactIntendedUsage) {
	o.IntendedUsage = &v
}

func (o AddContactRegistryPropertiesCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AddContactRegistryPropertiesCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["properties"] = o.Properties
	if !isNil(o.IntendedUsage) {
		toSerialize["intendedUsage"] = o.IntendedUsage
	}
	return toSerialize, nil
}

func (o *AddContactRegistryPropertiesCommand) UnmarshalJSON(data []byte) (err error) {
	varAddContactRegistryPropertiesCommand := _AddContactRegistryPropertiesCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAddContactRegistryPropertiesCommand)

	if err != nil {
		return err
	}

	*o = AddContactRegistryPropertiesCommand(varAddContactRegistryPropertiesCommand)

	return err
}
