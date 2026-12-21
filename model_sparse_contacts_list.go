// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseContactsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ContactsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ContactsList and its guarantees back.
type SparseContactsList struct {
	Pagination Pagination `json:"pagination"`
	// The contacts matching the request
	Entities []SparseContact `json:"entities"`
}

type _SparseContactsList SparseContactsList

// NewSparseContactsList returns a SparseContactsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseContactsList(pagination Pagination, entities []SparseContact) *SparseContactsList {
	this := SparseContactsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseContactsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseContactsList) GetEntities() []SparseContact {
	if o == nil {
		var ret []SparseContact
		return ret
	}

	return o.Entities
}

func (o SparseContactsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseContactsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseContactsList) UnmarshalJSON(data []byte) (err error) {
	varSparseContactsList := _SparseContactsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseContactsList)

	if err != nil {
		return err
	}

	*o = SparseContactsList(varSparseContactsList)
	if o.Entities == nil {
		o.Entities = []SparseContact{}
	}

	return err
}
