// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ProviderNotification A notification relayed from a provider
type ProviderNotification struct {
	Notification
	// The object the notification is about, when the provider names one.
	Payload *ProviderNotificationPayload `json:"payload,omitempty"`
}

type _ProviderNotification ProviderNotification

// NewProviderNotification returns a ProviderNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *ProviderNotification {
	this := ProviderNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *ProviderNotification) GetPayload() ProviderNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ProviderNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o ProviderNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderNotification) toMap() (map[string]interface{}, error) {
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

func (o *ProviderNotification) UnmarshalJSON(data []byte) (err error) {
	// _ProviderNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ProviderNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload *ProviderNotificationPayload `json:"payload,omitempty"`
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
