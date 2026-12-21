// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// RefundBillableNotification The Notification sent with eventType RefundBillableEvent, the payload of which is a RefundProcessesNotificationPayload
type RefundBillableNotification struct {
	Notification
	Payload *RefundProcessesNotificationPayload `json:"payload,omitempty"`
}

type _RefundBillableNotification RefundBillableNotification

// NewRefundBillableNotification returns a RefundBillableNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRefundBillableNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *RefundBillableNotification {
	this := RefundBillableNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *RefundBillableNotification) GetPayload() RefundProcessesNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret RefundProcessesNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o RefundBillableNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RefundBillableNotification) toMap() (map[string]interface{}, error) {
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

func (o *RefundBillableNotification) UnmarshalJSON(data []byte) (err error) {
	// _RefundBillableNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = RefundBillableNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload *RefundProcessesNotificationPayload `json:"payload,omitempty"`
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
