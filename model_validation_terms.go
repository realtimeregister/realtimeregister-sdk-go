// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ValidationTerms Terms and conditions for a validation category
type ValidationTerms struct {
	// The version of the terms and conditions
	Version int32 `json:"version"`
	// Expiry date of the terms and conditions
	ValidUntil *time.Time `json:"validUntil,omitempty"`
	// The content of the terms and conditions
	Terms string `json:"terms"`
}

type _ValidationTerms ValidationTerms

// NewValidationTerms returns a ValidationTerms with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidationTerms(version int32, terms string) *ValidationTerms {
	this := ValidationTerms{}
	this.Version = version
	this.Terms = terms
	return &this
}

// GetVersion returns the Version field value
func (o *ValidationTerms) GetVersion() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Version
}

// GetValidUntil returns the ValidUntil field value if set, zero value otherwise.
func (o *ValidationTerms) GetValidUntil() time.Time {
	if o == nil || isNil(o.ValidUntil) {
		var ret time.Time
		return ret
	}
	return *o.ValidUntil
}

// GetTerms returns the Terms field value
func (o *ValidationTerms) GetTerms() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Terms
}

func (o ValidationTerms) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidationTerms) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["version"] = o.Version
	if !isNil(o.ValidUntil) {
		toSerialize["validUntil"] = o.ValidUntil
	}
	toSerialize["terms"] = o.Terms
	return toSerialize, nil
}

func (o *ValidationTerms) UnmarshalJSON(data []byte) (err error) {
	varValidationTerms := _ValidationTerms{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varValidationTerms)

	if err != nil {
		return err
	}

	*o = ValidationTerms(varValidationTerms)

	return err
}
