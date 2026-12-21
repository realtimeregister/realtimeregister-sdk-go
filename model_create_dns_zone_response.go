// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateDNSZoneResponse is a model of the api.
type CreateDNSZoneResponse struct {
	// The ID of the created DNS zone
	ID int64 `json:"id"`
}

type _CreateDnsZoneResponse CreateDNSZoneResponse

// NewCreateDNSZoneResponse returns a CreateDNSZoneResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateDNSZoneResponse(iD int64) *CreateDNSZoneResponse {
	this := CreateDNSZoneResponse{}
	this.ID = iD
	return &this
}

// GetID returns the ID field value
func (o *CreateDNSZoneResponse) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

func (o CreateDNSZoneResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateDNSZoneResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	return toSerialize, nil
}

func (o *CreateDNSZoneResponse) UnmarshalJSON(data []byte) (err error) {
	varCreateDnsZoneResponse := _CreateDnsZoneResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateDnsZoneResponse)

	if err != nil {
		return err
	}

	*o = CreateDNSZoneResponse(varCreateDnsZoneResponse)

	return err
}
