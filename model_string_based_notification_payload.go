// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// StringBasedNotificationPayload The payload of a BillingNotification, and of a generic Notification with eventType NotifySupportEvent or NotifySalesEvent. It wraps a text, which is not part of the JSON.
type StringBasedNotificationPayload struct {
	NotificationPayload
}

// NewStringBasedNotificationPayload returns a StringBasedNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewStringBasedNotificationPayload() *StringBasedNotificationPayload {
	this := StringBasedNotificationPayload{}
	return &this
}

func (o StringBasedNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o StringBasedNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	return toSerialize, nil
}
