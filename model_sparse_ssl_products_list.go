// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseSSLProductsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: SSLProductsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SSLProductsList and its guarantees back.
type SparseSSLProductsList struct {
	Pagination Pagination `json:"pagination"`
	// The SSL products matching the request
	Entities []SparseSSLProduct `json:"entities"`
}

type _SparseSslProductsList SparseSSLProductsList

// NewSparseSSLProductsList returns a SparseSSLProductsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSSLProductsList(pagination Pagination, entities []SparseSSLProduct) *SparseSSLProductsList {
	this := SparseSSLProductsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseSSLProductsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseSSLProductsList) GetEntities() []SparseSSLProduct {
	if o == nil {
		var ret []SparseSSLProduct
		return ret
	}

	return o.Entities
}

func (o SparseSSLProductsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSSLProductsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseSSLProductsList) UnmarshalJSON(data []byte) (err error) {
	varSparseSslProductsList := _SparseSslProductsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseSslProductsList)

	if err != nil {
		return err
	}

	*o = SparseSSLProductsList(varSparseSslProductsList)
	if o.Entities == nil {
		o.Entities = []SparseSSLProduct{}
	}

	return err
}
