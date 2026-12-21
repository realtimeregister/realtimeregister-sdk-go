// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DomainNotification A notification about a domain
type DomainNotification struct {
	Notification
	// The domain name; use processIdentifier instead
	//
	// Deprecated: the api reference says so.
	DomainName string `json:"domainName"`
	// The status of the domain at the time of the event, one of: `OK`, `PENDING`, `COMPLETED`, `FAILED`, `CANCELLED`, `FOA_REQUIRED`, `PREMIUM-CHANGE`
	SubjectStatus string `json:"subjectStatus"`
}

type _DomainNotification DomainNotification

// NewDomainNotification returns a DomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainNotification(domainName string, subjectStatus string, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *DomainNotification {
	this := DomainNotification{}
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

// GetDomainName returns the DomainName field value
//
// Deprecated: the api reference says so (The domain name; use processIdentifier instead).
func (o *DomainNotification) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetSubjectStatus returns the SubjectStatus field value
func (o *DomainNotification) GetSubjectStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SubjectStatus
}

func (o DomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	toSerialize["domainName"] = o.DomainName
	toSerialize["subjectStatus"] = o.SubjectStatus
	return toSerialize, nil
}

func (o *DomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _DomainNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = DomainNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		DomainName    string `json:"domainName"`
		SubjectStatus string `json:"subjectStatus"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.DomainName = own.DomainName
	o.SubjectStatus = own.SubjectStatus
	return nil
}
