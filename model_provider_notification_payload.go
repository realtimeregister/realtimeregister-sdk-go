// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ProviderNotificationPayload The payload of a ProviderNotification
type ProviderNotificationPayload struct {
	NotificationPayload
	// The identifier of the object: domain name, host name or contact handle
	Identifier *string                         `json:"identifier,omitempty"`
	Type       *ProviderNotificationObjectType `json:"type,omitempty"`
}

// NewProviderNotificationPayload returns a ProviderNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderNotificationPayload() *ProviderNotificationPayload {
	this := ProviderNotificationPayload{}
	return &this
}

// GetIdentifier returns the Identifier field value if set, zero value otherwise.
func (o *ProviderNotificationPayload) GetIdentifier() string {
	if o == nil || isNil(o.Identifier) {
		var ret string
		return ret
	}
	return *o.Identifier
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *ProviderNotificationPayload) GetType() ProviderNotificationObjectType {
	if o == nil || isNil(o.Type) {
		var ret ProviderNotificationObjectType
		return ret
	}
	return *o.Type
}

func (o ProviderNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.Identifier) {
		toSerialize["identifier"] = o.Identifier
	}
	if !isNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	return toSerialize, nil
}
