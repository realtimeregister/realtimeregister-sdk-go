// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseCountriesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: CountriesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full CountriesList and its guarantees back.
type SparseCountriesList struct {
	Pagination Pagination `json:"pagination"`
	// The countries matching the request
	Entities []SparseCountry `json:"entities"`
}

type _SparseCountriesList SparseCountriesList

// NewSparseCountriesList returns a SparseCountriesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseCountriesList(pagination Pagination, entities []SparseCountry) *SparseCountriesList {
	this := SparseCountriesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseCountriesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseCountriesList) GetEntities() []SparseCountry {
	if o == nil {
		var ret []SparseCountry
		return ret
	}

	return o.Entities
}

func (o SparseCountriesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseCountriesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseCountriesList) UnmarshalJSON(data []byte) (err error) {
	varSparseCountriesList := _SparseCountriesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseCountriesList)

	if err != nil {
		return err
	}

	*o = SparseCountriesList(varSparseCountriesList)
	if o.Entities == nil {
		o.Entities = []SparseCountry{}
	}

	return err
}
