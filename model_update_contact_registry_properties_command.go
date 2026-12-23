// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateContactRegistryPropertiesCommand Command to update registry-specific properties of a contact.
type UpdateContactRegistryPropertiesCommand struct {
	// Contact registry properties, map of property name and property value. Existing properties that are not in the map are removed, all of them when it is empty or omitted
	Properties map[string]string `json:"properties,omitempty"`
}

// NewUpdateContactRegistryPropertiesCommand returns a UpdateContactRegistryPropertiesCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateContactRegistryPropertiesCommand() *UpdateContactRegistryPropertiesCommand {
	this := UpdateContactRegistryPropertiesCommand{}
	return &this
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *UpdateContactRegistryPropertiesCommand) GetProperties() map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]string
		return ret
	}
	return o.Properties
}

// SetProperties sets the Properties field.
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
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	return toSerialize, nil
}
