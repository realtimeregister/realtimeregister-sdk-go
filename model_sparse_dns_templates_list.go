// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseDNSTemplatesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: DNSTemplatesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DNSTemplatesList and its guarantees back.
type SparseDNSTemplatesList struct {
	Pagination Pagination `json:"pagination"`
	// The DNS templates matching the request
	Entities []SparseDNSTemplate `json:"entities"`
}

type _SparseDnsTemplatesList SparseDNSTemplatesList

// NewSparseDNSTemplatesList returns a SparseDNSTemplatesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDNSTemplatesList(pagination Pagination, entities []SparseDNSTemplate) *SparseDNSTemplatesList {
	this := SparseDNSTemplatesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseDNSTemplatesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseDNSTemplatesList) GetEntities() []SparseDNSTemplate {
	if o == nil {
		var ret []SparseDNSTemplate
		return ret
	}

	return o.Entities
}

func (o SparseDNSTemplatesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDNSTemplatesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseDNSTemplatesList) UnmarshalJSON(data []byte) (err error) {
	varSparseDnsTemplatesList := _SparseDnsTemplatesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseDnsTemplatesList)

	if err != nil {
		return err
	}

	*o = SparseDNSTemplatesList(varSparseDnsTemplatesList)
	if o.Entities == nil {
		o.Entities = []SparseDNSTemplate{}
	}

	return err
}
