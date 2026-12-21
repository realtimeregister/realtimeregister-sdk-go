// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// UpdateContactNotification The Notification sent with eventType UpdateContactEvent, the payload of which is a ChangeNotificationPayload
type UpdateContactNotification struct {
	Notification
	Payload *ChangeNotificationPayload `json:"payload,omitempty"`
}

type _UpdateContactNotification UpdateContactNotification

// NewUpdateContactNotification returns a UpdateContactNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateContactNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *UpdateContactNotification {
	this := UpdateContactNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *UpdateContactNotification) GetPayload() ChangeNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ChangeNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o UpdateContactNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateContactNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	return toSerialize, nil
}

func (o *UpdateContactNotification) UnmarshalJSON(data []byte) (err error) {
	// _UpdateContactNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = UpdateContactNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload *ChangeNotificationPayload `json:"payload,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	return nil
}
