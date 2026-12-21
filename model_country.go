// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Country A country
type Country struct {
	// The postal code validation regular expression pattern
	PostalCodePattern *string `json:"postalCodePattern,omitempty"`
	// A example postal code
	PostalCodeExample *string `json:"postalCodeExample,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Code string `json:"code"`
	// The ISO 3166-1 english country name
	Name string `json:"name"`
}

type _Country Country

// NewCountry returns a Country with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCountry(code string, name string) *Country {
	this := Country{}
	this.Code = code
	this.Name = name
	return &this
}

// GetPostalCodePattern returns the PostalCodePattern field value if set, zero value otherwise.
func (o *Country) GetPostalCodePattern() string {
	if o == nil || isNil(o.PostalCodePattern) {
		var ret string
		return ret
	}
	return *o.PostalCodePattern
}

// GetPostalCodeExample returns the PostalCodeExample field value if set, zero value otherwise.
func (o *Country) GetPostalCodeExample() string {
	if o == nil || isNil(o.PostalCodeExample) {
		var ret string
		return ret
	}
	return *o.PostalCodeExample
}

// GetCode returns the Code field value
func (o *Country) GetCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Code
}

// GetName returns the Name field value
func (o *Country) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

func (o Country) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Country) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.PostalCodePattern) {
		toSerialize["postalCodePattern"] = o.PostalCodePattern
	}
	if !isNil(o.PostalCodeExample) {
		toSerialize["postalCodeExample"] = o.PostalCodeExample
	}
	toSerialize["code"] = o.Code
	toSerialize["name"] = o.Name
	return toSerialize, nil
}

func (o *Country) UnmarshalJSON(data []byte) (err error) {
	varCountry := _Country{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCountry)

	if err != nil {
		return err
	}

	*o = Country(varCountry)

	return err
}
