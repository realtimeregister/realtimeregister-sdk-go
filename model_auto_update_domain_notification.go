// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// AutoUpdateDomainNotification The DomainNotification sent with eventType AutoUpdateDomainEvent, the payload of which is a ChangeNotificationPayload
type AutoUpdateDomainNotification struct {
	DomainNotification
	Payload *ChangeNotificationPayload `json:"payload,omitempty"`
}

type _AutoUpdateDomainNotification AutoUpdateDomainNotification

// NewAutoUpdateDomainNotification returns a AutoUpdateDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAutoUpdateDomainNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *AutoUpdateDomainNotification {
	this := AutoUpdateDomainNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.DomainName = domainName
	this.SubjectStatus = subjectStatus
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *AutoUpdateDomainNotification) GetPayload() ChangeNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ChangeNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o AutoUpdateDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AutoUpdateDomainNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedDomainNotification, errDomainNotification := json.Marshal(o.DomainNotification)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	errDomainNotification = json.Unmarshal([]byte(serializedDomainNotification), &toSerialize)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	return toSerialize, nil
}

func (o *AutoUpdateDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _AutoUpdateDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = AutoUpdateDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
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
