// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseSiteLockAccountsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: SiteLockAccountsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SiteLockAccountsList and its guarantees back.
type SparseSiteLockAccountsList struct {
	Pagination Pagination `json:"pagination"`
	// The SiteLock accounts matching the request
	Entities []SparseSiteLockAccount `json:"entities"`
}

type _SparseSiteLockAccountsList SparseSiteLockAccountsList

// NewSparseSiteLockAccountsList returns a SparseSiteLockAccountsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSiteLockAccountsList(pagination Pagination, entities []SparseSiteLockAccount) *SparseSiteLockAccountsList {
	this := SparseSiteLockAccountsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseSiteLockAccountsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseSiteLockAccountsList) GetEntities() []SparseSiteLockAccount {
	if o == nil {
		var ret []SparseSiteLockAccount
		return ret
	}

	return o.Entities
}

func (o SparseSiteLockAccountsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSiteLockAccountsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseSiteLockAccountsList) UnmarshalJSON(data []byte) (err error) {
	varSparseSiteLockAccountsList := _SparseSiteLockAccountsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseSiteLockAccountsList)

	if err != nil {
		return err
	}

	*o = SparseSiteLockAccountsList(varSparseSiteLockAccountsList)
	if o.Entities == nil {
		o.Entities = []SparseSiteLockAccount{}
	}

	return err
}
