// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// RenewDomainNotification A notification about the renewal of a domain
type RenewDomainNotification struct {
	DomainNotification
	// The end of the validity period of the domain after the renewal
	ExpiryDate time.Time `json:"expiryDate"`
}

type _RenewDomainNotification RenewDomainNotification

// NewRenewDomainNotification returns a RenewDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRenewDomainNotification(expiryDate time.Time, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *RenewDomainNotification {
	this := RenewDomainNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.DomainName = domainName
	this.SubjectStatus = subjectStatus
	this.ExpiryDate = expiryDate
	return &this
}

// GetExpiryDate returns the ExpiryDate field value
func (o *RenewDomainNotification) GetExpiryDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.ExpiryDate
}

func (o RenewDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RenewDomainNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedDomainNotification, errDomainNotification := json.Marshal(o.DomainNotification)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	errDomainNotification = json.Unmarshal([]byte(serializedDomainNotification), &toSerialize)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	toSerialize["expiryDate"] = o.ExpiryDate
	return toSerialize, nil
}

func (o *RenewDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _RenewDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = RenewDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		ExpiryDate time.Time `json:"expiryDate"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.ExpiryDate = own.ExpiryDate
	return nil
}
