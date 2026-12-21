// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ProviderDowntimesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type ProviderDowntimesList struct {
	Pagination Pagination `json:"pagination"`
	// The provider downtime windows matching the request
	Entities []ProviderDowntime `json:"entities"`
}

type _ProviderDowntimesList ProviderDowntimesList

// NewProviderDowntimesList returns a ProviderDowntimesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderDowntimesList(pagination Pagination, entities []ProviderDowntime) *ProviderDowntimesList {
	this := ProviderDowntimesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *ProviderDowntimesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *ProviderDowntimesList) GetEntities() []ProviderDowntime {
	if o == nil {
		var ret []ProviderDowntime
		return ret
	}

	return o.Entities
}

func (o ProviderDowntimesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderDowntimesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *ProviderDowntimesList) UnmarshalJSON(data []byte) (err error) {
	varProviderDowntimesList := _ProviderDowntimesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProviderDowntimesList)

	if err != nil {
		return err
	}

	*o = ProviderDowntimesList(varProviderDowntimesList)
	if o.Entities == nil {
		o.Entities = []ProviderDowntime{}
	}

	return err
}
