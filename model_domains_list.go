// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type DomainsList struct {
	Pagination Pagination `json:"pagination"`
	// The domains matching the request
	Entities []Domain `json:"entities"`
}

type _DomainsList DomainsList

// NewDomainsList returns a DomainsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainsList(pagination Pagination, entities []Domain) *DomainsList {
	this := DomainsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *DomainsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *DomainsList) GetEntities() []Domain {
	if o == nil {
		var ret []Domain
		return ret
	}

	return o.Entities
}

func (o DomainsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *DomainsList) UnmarshalJSON(data []byte) (err error) {
	varDomainsList := _DomainsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainsList)

	if err != nil {
		return err
	}

	*o = DomainsList(varDomainsList)
	if o.Entities == nil {
		o.Entities = []Domain{}
	}

	return err
}
