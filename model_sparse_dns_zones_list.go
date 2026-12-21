// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseDNSZonesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: DNSZonesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DNSZonesList and its guarantees back.
type SparseDNSZonesList struct {
	Pagination Pagination `json:"pagination"`
	// The DNS zones matching the request
	Entities []SparseDNSZone `json:"entities"`
}

type _SparseDnsZonesList SparseDNSZonesList

// NewSparseDNSZonesList returns a SparseDNSZonesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDNSZonesList(pagination Pagination, entities []SparseDNSZone) *SparseDNSZonesList {
	this := SparseDNSZonesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseDNSZonesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseDNSZonesList) GetEntities() []SparseDNSZone {
	if o == nil {
		var ret []SparseDNSZone
		return ret
	}

	return o.Entities
}

func (o SparseDNSZonesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDNSZonesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseDNSZonesList) UnmarshalJSON(data []byte) (err error) {
	varSparseDnsZonesList := _SparseDnsZonesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseDnsZonesList)

	if err != nil {
		return err
	}

	*o = SparseDNSZonesList(varSparseDnsZonesList)
	if o.Entities == nil {
		o.Entities = []SparseDNSZone{}
	}

	return err
}
