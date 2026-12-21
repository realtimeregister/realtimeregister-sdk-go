// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// BrandTemplatesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type BrandTemplatesList struct {
	Pagination Pagination `json:"pagination"`
	// The brand templates matching the request
	Entities []BrandTemplate `json:"entities"`
}

type _BrandTemplatesList BrandTemplatesList

// NewBrandTemplatesList returns a BrandTemplatesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBrandTemplatesList(pagination Pagination, entities []BrandTemplate) *BrandTemplatesList {
	this := BrandTemplatesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *BrandTemplatesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *BrandTemplatesList) GetEntities() []BrandTemplate {
	if o == nil {
		var ret []BrandTemplate
		return ret
	}

	return o.Entities
}

func (o BrandTemplatesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BrandTemplatesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *BrandTemplatesList) UnmarshalJSON(data []byte) (err error) {
	varBrandTemplatesList := _BrandTemplatesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varBrandTemplatesList)

	if err != nil {
		return err
	}

	*o = BrandTemplatesList(varBrandTemplatesList)
	if o.Entities == nil {
		o.Entities = []BrandTemplate{}
	}

	return err
}
