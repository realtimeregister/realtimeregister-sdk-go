// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// MetadataProperty A registry specific contact property
type MetadataProperty struct {
	// Data type of property, one of `String`, `Date` or `Integer`
	Type string `json:"type"`
	// The name of the property
	Name string `json:"name"`
	// The textual label for the property
	Label string `json:"label"`
	// The textual description of the property
	Description string `json:"description"`
	// Whether or not the property is mandatory
	Mandatory bool `json:"mandatory"`
	// When restricted to a fixed set of values, a map of the allowed values with their textual description
	Values map[string]string `json:"values,omitempty"`
}

type _MetadataProperty MetadataProperty

// NewMetadataProperty returns a MetadataProperty with the properties the api requires, and no
// other: a property left unset is not sent.
func NewMetadataProperty(type_ string, name string, label string, description string, mandatory bool) *MetadataProperty {
	this := MetadataProperty{}
	this.Type = type_
	this.Name = name
	this.Label = label
	this.Description = description
	this.Mandatory = mandatory
	return &this
}

// GetType returns the Type field value
func (o *MetadataProperty) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetName returns the Name field value
func (o *MetadataProperty) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetLabel returns the Label field value
func (o *MetadataProperty) GetLabel() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Label
}

// GetDescription returns the Description field value
func (o *MetadataProperty) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Description
}

// GetMandatory returns the Mandatory field value
func (o *MetadataProperty) GetMandatory() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Mandatory
}

// GetValues returns the Values field value if set, zero value otherwise.
func (o *MetadataProperty) GetValues() map[string]string {
	if o == nil || isNil(o.Values) {
		var ret map[string]string
		return ret
	}
	return o.Values
}

func (o MetadataProperty) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o MetadataProperty) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["type"] = o.Type
	toSerialize["name"] = o.Name
	toSerialize["label"] = o.Label
	toSerialize["description"] = o.Description
	toSerialize["mandatory"] = o.Mandatory
	if !isNil(o.Values) {
		toSerialize["values"] = o.Values
	}
	return toSerialize, nil
}

func (o *MetadataProperty) UnmarshalJSON(data []byte) (err error) {
	varMetadataProperty := _MetadataProperty{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varMetadataProperty)

	if err != nil {
		return err
	}

	*o = MetadataProperty(varMetadataProperty)

	return err
}
