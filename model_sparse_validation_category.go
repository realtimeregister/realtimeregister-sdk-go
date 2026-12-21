// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseValidationCategory A contact validation category
//
// The shape a `fields` selection answers with: ValidationCategory with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ValidationCategory and its guarantees back.
type SparseValidationCategory struct {
	// The validation category name
	Name *string `json:"name,omitempty"`
	// The description of the validation category
	Description *string `json:"description,omitempty"`
	// The contact fields which have to be validated, left out for a category that only requires accepting its terms
	Fields []string `json:"fields,omitempty"`
	// The terms and conditions for the validation category
	Terms []ValidationTerms `json:"terms,omitempty"`
	// The maximum age of a validation in days, after which the contact has to be validated again
	MaxAge *int32 `json:"maxAge,omitempty"`
}

// NewSparseValidationCategory returns a SparseValidationCategory with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseValidationCategory() *SparseValidationCategory {
	this := SparseValidationCategory{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseValidationCategory) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SparseValidationCategory) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetFields returns the Fields field value if set, zero value otherwise.
func (o *SparseValidationCategory) GetFields() []string {
	if o == nil || isNil(o.Fields) {
		var ret []string
		return ret
	}
	return o.Fields
}

// GetTerms returns the Terms field value if set, zero value otherwise.
func (o *SparseValidationCategory) GetTerms() []ValidationTerms {
	if o == nil || isNil(o.Terms) {
		var ret []ValidationTerms
		return ret
	}
	return o.Terms
}

// GetMaxAge returns the MaxAge field value if set, zero value otherwise.
func (o *SparseValidationCategory) GetMaxAge() int32 {
	if o == nil || isNil(o.MaxAge) {
		var ret int32
		return ret
	}
	return *o.MaxAge
}

func (o SparseValidationCategory) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseValidationCategory) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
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
