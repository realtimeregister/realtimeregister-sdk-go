// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ContactsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type ContactsList struct {
	Pagination Pagination `json:"pagination"`
	// The contacts matching the request
	Entities []Contact `json:"entities"`
}

type _ContactsList ContactsList

// NewContactsList returns a ContactsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactsList(pagination Pagination, entities []Contact) *ContactsList {
	this := ContactsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *ContactsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *ContactsList) GetEntities() []Contact {
	if o == nil {
		var ret []Contact
		return ret
	}

	return o.Entities
}

func (o ContactsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *ContactsList) UnmarshalJSON(data []byte) (err error) {
	varContactsList := _ContactsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactsList)

	if err != nil {
		return err
	}

	*o = ContactsList(varContactsList)
	if o.Entities == nil {
		o.Entities = []Contact{}
	}

	return err
}
