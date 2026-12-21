// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// RegistryAccountsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type RegistryAccountsList struct {
	Pagination Pagination `json:"pagination"`
	// The registry accounts matching the request
	Entities []RegistryAccount `json:"entities"`
}

type _RegistryAccountsList RegistryAccountsList

// NewRegistryAccountsList returns a RegistryAccountsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRegistryAccountsList(pagination Pagination, entities []RegistryAccount) *RegistryAccountsList {
	this := RegistryAccountsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *RegistryAccountsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *RegistryAccountsList) GetEntities() []RegistryAccount {
	if o == nil {
		var ret []RegistryAccount
		return ret
	}

	return o.Entities
}

func (o RegistryAccountsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RegistryAccountsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *RegistryAccountsList) UnmarshalJSON(data []byte) (err error) {
	varRegistryAccountsList := _RegistryAccountsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRegistryAccountsList)

	if err != nil {
		return err
	}

	*o = RegistryAccountsList(varRegistryAccountsList)
	if o.Entities == nil {
		o.Entities = []RegistryAccount{}
	}

	return err
}
