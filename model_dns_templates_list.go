// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DNSTemplatesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type DNSTemplatesList struct {
	Pagination Pagination `json:"pagination"`
	// The DNS templates matching the request
	Entities []DNSTemplate `json:"entities"`
}

type _DnsTemplatesList DNSTemplatesList

// NewDNSTemplatesList returns a DNSTemplatesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSTemplatesList(pagination Pagination, entities []DNSTemplate) *DNSTemplatesList {
	this := DNSTemplatesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *DNSTemplatesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *DNSTemplatesList) GetEntities() []DNSTemplate {
	if o == nil {
		var ret []DNSTemplate
		return ret
	}

	return o.Entities
}

func (o DNSTemplatesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSTemplatesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *DNSTemplatesList) UnmarshalJSON(data []byte) (err error) {
	varDnsTemplatesList := _DnsTemplatesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDnsTemplatesList)

	if err != nil {
		return err
	}

	*o = DNSTemplatesList(varDnsTemplatesList)
	if o.Entities == nil {
		o.Entities = []DNSTemplate{}
	}

	return err
}
