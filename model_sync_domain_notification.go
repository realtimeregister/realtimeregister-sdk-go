// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SyncDomainNotification A notification about the synchronization of a domain with the registry
type SyncDomainNotification struct {
	DomainNotification
	// The properties the sync changed, when it changed the domain.
	Payload *ChangeNotificationPayload `json:"payload,omitempty"`
	// The date the domain was registered
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The end of the validity period of the domain
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
}

type _SyncDomainNotification SyncDomainNotification

// NewSyncDomainNotification returns a SyncDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSyncDomainNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *SyncDomainNotification {
	this := SyncDomainNotification{}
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
func (o *SyncDomainNotification) GetPayload() ChangeNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ChangeNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SyncDomainNotification) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SyncDomainNotification) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

func (o SyncDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SyncDomainNotification) toMap() (map[string]interface{}, error) {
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
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	return toSerialize, nil
}

func (o *SyncDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _SyncDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SyncDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		Payload     *ChangeNotificationPayload `json:"payload,omitempty"`
		CreatedDate *time.Time                 `json:"createdDate,omitempty"`
		ExpiryDate  *time.Time                 `json:"expiryDate,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	o.CreatedDate = own.CreatedDate
	o.ExpiryDate = own.ExpiryDate
	return nil
}
