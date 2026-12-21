// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseValidationCategoriesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ValidationCategoriesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ValidationCategoriesList and its guarantees back.
type SparseValidationCategoriesList struct {
	Pagination Pagination `json:"pagination"`
	// The validation categories matching the request
	Entities []SparseValidationCategory `json:"entities"`
}

type _SparseValidationCategoriesList SparseValidationCategoriesList

// NewSparseValidationCategoriesList returns a SparseValidationCategoriesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseValidationCategoriesList(pagination Pagination, entities []SparseValidationCategory) *SparseValidationCategoriesList {
	this := SparseValidationCategoriesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseValidationCategoriesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseValidationCategoriesList) GetEntities() []SparseValidationCategory {
	if o == nil {
		var ret []SparseValidationCategory
		return ret
	}

	return o.Entities
}

func (o SparseValidationCategoriesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseValidationCategoriesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseValidationCategoriesList) UnmarshalJSON(data []byte) (err error) {
	varSparseValidationCategoriesList := _SparseValidationCategoriesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseValidationCategoriesList)

	if err != nil {
		return err
	}

	*o = SparseValidationCategoriesList(varSparseValidationCategoriesList)
	if o.Entities == nil {
		o.Entities = []SparseValidationCategory{}
	}

	return err
}
