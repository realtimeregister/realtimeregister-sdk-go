// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SiteLockAccountsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type SiteLockAccountsList struct {
	Pagination Pagination `json:"pagination"`
	// The SiteLock accounts matching the request
	Entities []SiteLockAccount `json:"entities"`
}

type _SiteLockAccountsList SiteLockAccountsList

// NewSiteLockAccountsList returns a SiteLockAccountsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockAccountsList(pagination Pagination, entities []SiteLockAccount) *SiteLockAccountsList {
	this := SiteLockAccountsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SiteLockAccountsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SiteLockAccountsList) GetEntities() []SiteLockAccount {
	if o == nil {
		var ret []SiteLockAccount
		return ret
	}

	return o.Entities
}

func (o SiteLockAccountsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockAccountsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SiteLockAccountsList) UnmarshalJSON(data []byte) (err error) {
	varSiteLockAccountsList := _SiteLockAccountsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockAccountsList)

	if err != nil {
		return err
	}

	*o = SiteLockAccountsList(varSiteLockAccountsList)
	if o.Entities == nil {
		o.Entities = []SiteLockAccount{}
	}

	return err
}
