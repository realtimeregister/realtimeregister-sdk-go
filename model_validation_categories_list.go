// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ValidationCategoriesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type ValidationCategoriesList struct {
	Pagination Pagination `json:"pagination"`
	// The validation categories matching the request
	Entities []ValidationCategory `json:"entities"`
}

type _ValidationCategoriesList ValidationCategoriesList

// NewValidationCategoriesList returns a ValidationCategoriesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidationCategoriesList(pagination Pagination, entities []ValidationCategory) *ValidationCategoriesList {
	this := ValidationCategoriesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *ValidationCategoriesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *ValidationCategoriesList) GetEntities() []ValidationCategory {
	if o == nil {
		var ret []ValidationCategory
		return ret
	}

	return o.Entities
}

func (o ValidationCategoriesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidationCategoriesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *ValidationCategoriesList) UnmarshalJSON(data []byte) (err error) {
	varValidationCategoriesList := _ValidationCategoriesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varValidationCategoriesList)

	if err != nil {
		return err
	}

	*o = ValidationCategoriesList(varValidationCategoriesList)
	if o.Entities == nil {
		o.Entities = []ValidationCategory{}
	}

	return err
}
