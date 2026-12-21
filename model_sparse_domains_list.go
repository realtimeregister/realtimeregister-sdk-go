// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseDomainsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: DomainsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DomainsList and its guarantees back.
type SparseDomainsList struct {
	Pagination Pagination `json:"pagination"`
	// The domains matching the request
	Entities []SparseDomain `json:"entities"`
}

type _SparseDomainsList SparseDomainsList

// NewSparseDomainsList returns a SparseDomainsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDomainsList(pagination Pagination, entities []SparseDomain) *SparseDomainsList {
	this := SparseDomainsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseDomainsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseDomainsList) GetEntities() []SparseDomain {
	if o == nil {
		var ret []SparseDomain
		return ret
	}

	return o.Entities
}

func (o SparseDomainsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDomainsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseDomainsList) UnmarshalJSON(data []byte) (err error) {
	varSparseDomainsList := _SparseDomainsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseDomainsList)

	if err != nil {
		return err
	}

	*o = SparseDomainsList(varSparseDomainsList)
	if o.Entities == nil {
		o.Entities = []SparseDomain{}
	}

	return err
}
