// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// InvalidBrandNotification The Notification sent with eventType InvalidBrandEvent, the payload of which is a InvalidBrandNotificationReportPayload
type InvalidBrandNotification struct {
	Notification
	Payload *InvalidBrandNotificationReportPayload `json:"payload,omitempty"`
}

type _InvalidBrandNotification InvalidBrandNotification

// NewInvalidBrandNotification returns a InvalidBrandNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInvalidBrandNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *InvalidBrandNotification {
	this := InvalidBrandNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *InvalidBrandNotification) GetPayload() InvalidBrandNotificationReportPayload {
	if o == nil || isNil(o.Payload) {
		var ret InvalidBrandNotificationReportPayload
		return ret
	}
	return *o.Payload
}

func (o InvalidBrandNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InvalidBrandNotification) toMap() (map[string]interface{}, error) {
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

func (o *InvalidBrandNotification) UnmarshalJSON(data []byte) (err error) {
	// _InvalidBrandNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InvalidBrandNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload *InvalidBrandNotificationReportPayload `json:"payload,omitempty"`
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
