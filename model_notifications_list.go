// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// NotificationsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type NotificationsList struct {
	Pagination Pagination `json:"pagination"`
	// The notifications matching the request
	Entities []Notification `json:"entities"`
}

type _NotificationsList NotificationsList

// NewNotificationsList returns a NotificationsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNotificationsList(pagination Pagination, entities []Notification) *NotificationsList {
	this := NotificationsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *NotificationsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *NotificationsList) GetEntities() []Notification {
	if o == nil {
		var ret []Notification
		return ret
	}

	return o.Entities
}

func (o NotificationsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NotificationsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *NotificationsList) UnmarshalJSON(data []byte) (err error) {
	varNotificationsList := _NotificationsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varNotificationsList)

	if err != nil {
		return err
	}

	*o = NotificationsList(varNotificationsList)
	if o.Entities == nil {
		o.Entities = []Notification{}
	}

	return err
}
