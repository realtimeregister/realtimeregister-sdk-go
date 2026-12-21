// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// HostsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type HostsList struct {
	Pagination Pagination `json:"pagination"`
	// The hosts matching the request
	Entities []Host `json:"entities"`
}

type _HostsList HostsList

// NewHostsList returns a HostsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostsList(pagination Pagination, entities []Host) *HostsList {
	this := HostsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *HostsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *HostsList) GetEntities() []Host {
	if o == nil {
		var ret []Host
		return ret
	}

	return o.Entities
}

func (o HostsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *HostsList) UnmarshalJSON(data []byte) (err error) {
	varHostsList := _HostsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varHostsList)

	if err != nil {
		return err
	}

	*o = HostsList(varHostsList)
	if o.Entities == nil {
		o.Entities = []Host{}
	}

	return err
}
