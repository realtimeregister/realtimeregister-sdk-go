// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// AbuseDomainNotification A notification that an abuse check flagged a domain
type AbuseDomainNotification struct {
	DomainNotification
	// The abuse indicators found for the domain
	Payload *AbuseDomainNotificationPayload `json:"payload,omitempty"`
}

type _AbuseDomainNotification AbuseDomainNotification

// NewAbuseDomainNotification returns a AbuseDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAbuseDomainNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *AbuseDomainNotification {
	this := AbuseDomainNotification{}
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
func (o *AbuseDomainNotification) GetPayload() AbuseDomainNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret AbuseDomainNotificationPayload
		return ret
	}
	return *o.Payload
}

func (o AbuseDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AbuseDomainNotification) toMap() (map[string]interface{}, error) {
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

func (o *AbuseDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _AbuseDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = AbuseDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		Payload *AbuseDomainNotificationPayload `json:"payload,omitempty"`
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
