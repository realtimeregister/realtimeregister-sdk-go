// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseProviderDowntimesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ProviderDowntimesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ProviderDowntimesList and its guarantees back.
type SparseProviderDowntimesList struct {
	Pagination Pagination `json:"pagination"`
	// The provider downtime windows matching the request
	Entities []SparseProviderDowntime `json:"entities"`
}

type _SparseProviderDowntimesList SparseProviderDowntimesList

// NewSparseProviderDowntimesList returns a SparseProviderDowntimesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseProviderDowntimesList(pagination Pagination, entities []SparseProviderDowntime) *SparseProviderDowntimesList {
	this := SparseProviderDowntimesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseProviderDowntimesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseProviderDowntimesList) GetEntities() []SparseProviderDowntime {
	if o == nil {
		var ret []SparseProviderDowntime
		return ret
	}

	return o.Entities
}

func (o SparseProviderDowntimesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseProviderDowntimesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseProviderDowntimesList) UnmarshalJSON(data []byte) (err error) {
	varSparseProviderDowntimesList := _SparseProviderDowntimesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseProviderDowntimesList)

	if err != nil {
		return err
	}

	*o = SparseProviderDowntimesList(varSparseProviderDowntimesList)
	if o.Entities == nil {
		o.Entities = []SparseProviderDowntime{}
	}

	return err
}
