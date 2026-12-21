// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseNotificationsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: NotificationsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full NotificationsList and its guarantees back.
type SparseNotificationsList struct {
	Pagination Pagination `json:"pagination"`
	// The notifications matching the request
	Entities []SparseNotification `json:"entities"`
}

type _SparseNotificationsList SparseNotificationsList

// NewSparseNotificationsList returns a SparseNotificationsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseNotificationsList(pagination Pagination, entities []SparseNotification) *SparseNotificationsList {
	this := SparseNotificationsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseNotificationsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseNotificationsList) GetEntities() []SparseNotification {
	if o == nil {
		var ret []SparseNotification
		return ret
	}

	return o.Entities
}

func (o SparseNotificationsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseNotificationsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseNotificationsList) UnmarshalJSON(data []byte) (err error) {
	varSparseNotificationsList := _SparseNotificationsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseNotificationsList)

	if err != nil {
		return err
	}

	*o = SparseNotificationsList(varSparseNotificationsList)
	if o.Entities == nil {
		o.Entities = []SparseNotification{}
	}

	return err
}
