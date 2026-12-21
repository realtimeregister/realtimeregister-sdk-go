// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CountriesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type CountriesList struct {
	Pagination Pagination `json:"pagination"`
	// The countries matching the request
	Entities []Country `json:"entities"`
}

type _CountriesList CountriesList

// NewCountriesList returns a CountriesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCountriesList(pagination Pagination, entities []Country) *CountriesList {
	this := CountriesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *CountriesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *CountriesList) GetEntities() []Country {
	if o == nil {
		var ret []Country
		return ret
	}

	return o.Entities
}

func (o CountriesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CountriesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *CountriesList) UnmarshalJSON(data []byte) (err error) {
	varCountriesList := _CountriesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCountriesList)

	if err != nil {
		return err
	}

	*o = CountriesList(varCountriesList)
	if o.Entities == nil {
		o.Entities = []Country{}
	}

	return err
}
