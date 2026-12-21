// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ContactValidation A validation category the contact has validated
type ContactValidation struct {
	// The date the contact has validated this category
	ValidatedOn time.Time `json:"validatedOn"`
	// Who validated the category
	ValidatedBy *string `json:"validatedBy,omitempty"`
	// The address the validation was performed from
	ValidatedFrom *string `json:"validatedFrom,omitempty"`
	// The version of the category terms the contact has validated
	Version int32 `json:"version"`
	// The validation category
	Category *string `json:"category,omitempty"`
}

type _ContactValidation ContactValidation

// NewContactValidation returns a ContactValidation with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactValidation(validatedOn time.Time, version int32) *ContactValidation {
	this := ContactValidation{}
	this.ValidatedOn = validatedOn
	this.Version = version
	return &this
}

// GetValidatedOn returns the ValidatedOn field value
func (o *ContactValidation) GetValidatedOn() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.ValidatedOn
}

// GetValidatedBy returns the ValidatedBy field value if set, zero value otherwise.
func (o *ContactValidation) GetValidatedBy() string {
	if o == nil || isNil(o.ValidatedBy) {
		var ret string
		return ret
	}
	return *o.ValidatedBy
}

// GetValidatedFrom returns the ValidatedFrom field value if set, zero value otherwise.
func (o *ContactValidation) GetValidatedFrom() string {
	if o == nil || isNil(o.ValidatedFrom) {
		var ret string
		return ret
	}
	return *o.ValidatedFrom
}

// GetVersion returns the Version field value
func (o *ContactValidation) GetVersion() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Version
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *ContactValidation) GetCategory() string {
	if o == nil || isNil(o.Category) {
		var ret string
		return ret
	}
	return *o.Category
}

func (o ContactValidation) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactValidation) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["validatedOn"] = o.ValidatedOn
	if !isNil(o.ValidatedBy) {
		toSerialize["validatedBy"] = o.ValidatedBy
	}
	if !isNil(o.ValidatedFrom) {
		toSerialize["validatedFrom"] = o.ValidatedFrom
	}
	toSerialize["version"] = o.Version
	if !isNil(o.Category) {
		toSerialize["category"] = o.Category
	}
	return toSerialize, nil
}

func (o *ContactValidation) UnmarshalJSON(data []byte) (err error) {
	varContactValidation := _ContactValidation{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactValidation)

	if err != nil {
		return err
	}

	*o = ContactValidation(varContactValidation)

	return err
}
