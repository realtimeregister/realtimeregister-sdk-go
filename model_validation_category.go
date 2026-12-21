// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ValidationCategory A contact validation category
type ValidationCategory struct {
	// The validation category name
	Name string `json:"name"`
	// The description of the validation category
	Description string `json:"description"`
	// The contact fields which have to be validated, left out for a category that only requires accepting its terms
	Fields []string `json:"fields,omitempty"`
	// The terms and conditions for the validation category
	Terms []ValidationTerms `json:"terms,omitempty"`
	// The maximum age of a validation in days, after which the contact has to be validated again
	MaxAge *int32 `json:"maxAge,omitempty"`
}

type _ValidationCategory ValidationCategory

// NewValidationCategory returns a ValidationCategory with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidationCategory(name string, description string) *ValidationCategory {
	this := ValidationCategory{}
	this.Name = name
	this.Description = description
	return &this
}

// GetName returns the Name field value
func (o *ValidationCategory) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetDescription returns the Description field value
func (o *ValidationCategory) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Description
}

// GetFields returns the Fields field value if set, zero value otherwise.
func (o *ValidationCategory) GetFields() []string {
	if o == nil || isNil(o.Fields) {
		var ret []string
		return ret
	}
	return o.Fields
}

// GetTerms returns the Terms field value if set, zero value otherwise.
func (o *ValidationCategory) GetTerms() []ValidationTerms {
	if o == nil || isNil(o.Terms) {
		var ret []ValidationTerms
		return ret
	}
	return o.Terms
}

// GetMaxAge returns the MaxAge field value if set, zero value otherwise.
func (o *ValidationCategory) GetMaxAge() int32 {
	if o == nil || isNil(o.MaxAge) {
		var ret int32
		return ret
	}
	return *o.MaxAge
}

func (o ValidationCategory) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidationCategory) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["description"] = o.Description
	if !isNil(o.Fields) {
		toSerialize["fields"] = o.Fields
	}
	if !isNil(o.Terms) {
		toSerialize["terms"] = o.Terms
	}
	if !isNil(o.MaxAge) {
		toSerialize["maxAge"] = o.MaxAge
	}
	return toSerialize, nil
}

func (o *ValidationCategory) UnmarshalJSON(data []byte) (err error) {
	varValidationCategory := _ValidationCategory{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varValidationCategory)

	if err != nil {
		return err
	}

	*o = ValidationCategory(varValidationCategory)

	return err
}
