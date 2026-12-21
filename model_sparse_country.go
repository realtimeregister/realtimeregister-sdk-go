// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseCountry A country
//
// The shape a `fields` selection answers with: Country with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Country and its guarantees back.
type SparseCountry struct {
	// The postal code validation regular expression pattern
	PostalCodePattern *string `json:"postalCodePattern,omitempty"`
	// A example postal code
	PostalCodeExample *string `json:"postalCodeExample,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Code *string `json:"code,omitempty"`
	// The ISO 3166-1 english country name
	Name *string `json:"name,omitempty"`
}

// NewSparseCountry returns a SparseCountry with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseCountry() *SparseCountry {
	this := SparseCountry{}
	return &this
}

// GetPostalCodePattern returns the PostalCodePattern field value if set, zero value otherwise.
func (o *SparseCountry) GetPostalCodePattern() string {
	if o == nil || isNil(o.PostalCodePattern) {
		var ret string
		return ret
	}
	return *o.PostalCodePattern
}

// GetPostalCodeExample returns the PostalCodeExample field value if set, zero value otherwise.
func (o *SparseCountry) GetPostalCodeExample() string {
	if o == nil || isNil(o.PostalCodeExample) {
		var ret string
		return ret
	}
	return *o.PostalCodeExample
}

// GetCode returns the Code field value if set, zero value otherwise.
func (o *SparseCountry) GetCode() string {
	if o == nil || isNil(o.Code) {
		var ret string
		return ret
	}
	return *o.Code
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseCountry) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

func (o SparseCountry) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseCountry) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.PostalCodePattern) {
		toSerialize["postalCodePattern"] = o.PostalCodePattern
	}
	if !isNil(o.PostalCodeExample) {
		toSerialize["postalCodeExample"] = o.PostalCodeExample
	}
	if !isNil(o.Code) {
		toSerialize["code"] = o.Code
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	return toSerialize, nil
}
