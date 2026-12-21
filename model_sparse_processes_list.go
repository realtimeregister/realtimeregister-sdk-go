// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseProcessesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ProcessesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ProcessesList and its guarantees back.
type SparseProcessesList struct {
	Pagination Pagination `json:"pagination"`
	// The processes matching the request
	Entities []SparseProcess `json:"entities"`
}

type _SparseProcessesList SparseProcessesList

// NewSparseProcessesList returns a SparseProcessesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseProcessesList(pagination Pagination, entities []SparseProcess) *SparseProcessesList {
	this := SparseProcessesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseProcessesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseProcessesList) GetEntities() []SparseProcess {
	if o == nil {
		var ret []SparseProcess
		return ret
	}

	return o.Entities
}

func (o SparseProcessesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseProcessesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseProcessesList) UnmarshalJSON(data []byte) (err error) {
	varSparseProcessesList := _SparseProcessesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseProcessesList)

	if err != nil {
		return err
	}

	*o = SparseProcessesList(varSparseProcessesList)
	if o.Entities == nil {
		o.Entities = []SparseProcess{}
	}

	return err
}
