// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// CreateDomainNotification A notification about the registration of a domain
type CreateDomainNotification struct {
	DomainNotification
	// The date the domain was registered
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The end of the validity period of the domain
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
}

type _CreateDomainNotification CreateDomainNotification

// NewCreateDomainNotification returns a CreateDomainNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateDomainNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *CreateDomainNotification {
	this := CreateDomainNotification{}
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

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *CreateDomainNotification) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *CreateDomainNotification) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

func (o CreateDomainNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateDomainNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedDomainNotification, errDomainNotification := json.Marshal(o.DomainNotification)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	errDomainNotification = json.Unmarshal([]byte(serializedDomainNotification), &toSerialize)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	return toSerialize, nil
}

func (o *CreateDomainNotification) UnmarshalJSON(data []byte) (err error) {
	// _CreateDomainNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = CreateDomainNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		CreatedDate *time.Time `json:"createdDate,omitempty"`
		ExpiryDate  *time.Time `json:"expiryDate,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.CreatedDate = own.CreatedDate
	o.ExpiryDate = own.ExpiryDate
	return nil
}
