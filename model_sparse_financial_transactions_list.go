// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseFinancialTransactionsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: FinancialTransactionsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full FinancialTransactionsList and its guarantees back.
type SparseFinancialTransactionsList struct {
	Pagination Pagination `json:"pagination"`
	// The financial transactions matching the request
	Entities []SparseFinancialTransaction `json:"entities"`
}

type _SparseFinancialTransactionsList SparseFinancialTransactionsList

// NewSparseFinancialTransactionsList returns a SparseFinancialTransactionsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseFinancialTransactionsList(pagination Pagination, entities []SparseFinancialTransaction) *SparseFinancialTransactionsList {
	this := SparseFinancialTransactionsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseFinancialTransactionsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseFinancialTransactionsList) GetEntities() []SparseFinancialTransaction {
	if o == nil {
		var ret []SparseFinancialTransaction
		return ret
	}

	return o.Entities
}

func (o SparseFinancialTransactionsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseFinancialTransactionsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseFinancialTransactionsList) UnmarshalJSON(data []byte) (err error) {
	varSparseFinancialTransactionsList := _SparseFinancialTransactionsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseFinancialTransactionsList)

	if err != nil {
		return err
	}

	*o = SparseFinancialTransactionsList(varSparseFinancialTransactionsList)
	if o.Entities == nil {
		o.Entities = []SparseFinancialTransaction{}
	}

	return err
}
