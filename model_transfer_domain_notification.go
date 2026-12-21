// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// TransferDomainNotification A notification about the transfer of a domain
type TransferDomainNotification struct {
	DomainNotification
	// The properties that changed, on a transfer that changed properties of the domain.
	Payload *ChangeNotificationPayload `json:"payload,omitempty"`
	// The date the transfer was requested
	RequestedDate *time.Time `json:"requestedDate,omitempty"`
	// The date by which a pending transfer is acted on automatically, or the date the transfer was completed
	ActionDate *time.Time `json:"actionDate,omitempty"`
	// The end of the validity period of the domain, if the transfer changes it
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The type of transfer
	TransferType *TransferType `json:"transferType,omitempty"`
}

type _TransferDomainNotification TransferDomainNotification

// NewTransferDomainNotification returns a TransferDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTransferDomainNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *TransferDomainNotification {
	this := TransferDomainNotification{}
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
func (o *TransferDomainNotification) GetPayload() ChangeNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret ChangeNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetRequestedDate returns the RequestedDate field value if set, zero value otherwise.
func (o *TransferDomainNotification) GetRequestedDate() time.Time {
	if o == nil || isNil(o.RequestedDate) {
		var ret time.Time
		return ret
	}
	return *o.RequestedDate
}

// GetActionDate returns the ActionDate field value if set, zero value otherwise.
func (o *TransferDomainNotification) GetActionDate() time.Time {
	if o == nil || isNil(o.ActionDate) {
		var ret time.Time
		return ret
	}
	return *o.ActionDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *TransferDomainNotification) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetTransferType returns the TransferType field value if set, zero value otherwise.
func (o *TransferDomainNotification) GetTransferType() TransferType {
	if o == nil || isNil(o.TransferType) {
		var ret TransferType
		return ret
	}
	return *o.TransferType
}

func (o TransferDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TransferDomainNotification) toMap() (map[string]interface{}, error) {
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
	if !isNil(o.RequestedDate) {
		toSerialize["requestedDate"] = o.RequestedDate
	}
	if !isNil(o.ActionDate) {
		toSerialize["actionDate"] = o.ActionDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.TransferType) {
		toSerialize["transferType"] = o.TransferType
	}
	return toSerialize, nil
}

func (o *TransferDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _TransferDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = TransferDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		Payload       *ChangeNotificationPayload `json:"payload,omitempty"`
		RequestedDate *time.Time                 `json:"requestedDate,omitempty"`
		ActionDate    *time.Time                 `json:"actionDate,omitempty"`
		ExpiryDate    *time.Time                 `json:"expiryDate,omitempty"`
		TransferType  *TransferType              `json:"transferType,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	o.RequestedDate = own.RequestedDate
	o.ActionDate = own.ActionDate
	o.ExpiryDate = own.ExpiryDate
	o.TransferType = own.TransferType
	return nil
}
