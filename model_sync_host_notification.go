// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SyncHostNotification The HostNotification sent with eventType SyncHostEvent, the payload of which is a ChangeNotificationPayload
type SyncHostNotification struct {
	HostNotification
	Payload *ChangeNotificationPayload `json:"payload,omitempty"`
}

type _SyncHostNotification SyncHostNotification

// NewSyncHostNotification returns a SyncHostNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSyncHostNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *SyncHostNotification {
	this := SyncHostNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *SyncHostNotification) GetPayload() ChangeNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ChangeNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o SyncHostNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SyncHostNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedHostNotification, errHostNotification := json.Marshal(o.HostNotification)
	if errHostNotification != nil {
		return map[string]interface{}{}, errHostNotification
	}
	errHostNotification = json.Unmarshal([]byte(serializedHostNotification), &toSerialize)
	if errHostNotification != nil {
		return map[string]interface{}{}, errHostNotification
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	return toSerialize, nil
}

func (o *SyncHostNotification) UnmarshalJSON(data []byte) (err error) {
	// _SyncHostNotification embeds HostNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SyncHostNotification{}
	if err = rtrUnmarshal(data, &o.HostNotification); err != nil {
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
