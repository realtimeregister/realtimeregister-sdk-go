// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseProvidersList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ProvidersList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ProvidersList and its guarantees back.
type SparseProvidersList struct {
	Pagination Pagination `json:"pagination"`
	// The providers matching the request
	Entities []SparseRegistry `json:"entities"`
}

type _SparseProvidersList SparseProvidersList

// NewSparseProvidersList returns a SparseProvidersList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseProvidersList(pagination Pagination, entities []SparseRegistry) *SparseProvidersList {
	this := SparseProvidersList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseProvidersList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseProvidersList) GetEntities() []SparseRegistry {
	if o == nil {
		var ret []SparseRegistry
		return ret
	}

	return o.Entities
}

func (o SparseProvidersList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseProvidersList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseProvidersList) UnmarshalJSON(data []byte) (err error) {
	varSparseProvidersList := _SparseProvidersList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseProvidersList)

	if err != nil {
		return err
	}

	*o = SparseProvidersList(varSparseProvidersList)
	if o.Entities == nil {
		o.Entities = []SparseRegistry{}
	}

	return err
}
