// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// NotificationPayload The payload of a notification. Which type of payload a notification carries depends on its notificationType or, for the generic notifications, on its eventType.
type NotificationPayload struct {
	// Additional data of the notification, by name
	Data map[string]string `json:"data,omitempty"`
}

// NewNotificationPayload returns a NotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNotificationPayload() *NotificationPayload {
	this := NotificationPayload{}
	return &this
}

// GetData returns the Data field value if set, zero value otherwise.
func (o *NotificationPayload) GetData() map[string]string {
	if o == nil || isNil(o.Data) {
		var ret map[string]string
		return ret
	}
	return o.Data
}

func (o NotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Data) {
		toSerialize["data"] = o.Data
	}
	return toSerialize, nil
}
