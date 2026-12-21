// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ChangeNotificationPayload The payload of a DomainNotification or TransferDomainNotification, and of a generic Notification with eventType UpdateCustomerEvent, UpdateUserEvent, UserPasswordResetEvent or UpdateContactEvent
type ChangeNotificationPayload struct {
	NotificationPayload
	// The properties that changed, by name: an array of the old and the new value
	ChangedPropertiesMap map[string][]*string `json:"changedPropertiesMap,omitempty"`
	// Whether no property changed
	Empty *bool `json:"empty,omitempty"`
}

// NewChangeNotificationPayload returns a ChangeNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewChangeNotificationPayload() *ChangeNotificationPayload {
	this := ChangeNotificationPayload{}
	return &this
}

// GetChangedPropertiesMap returns the ChangedPropertiesMap field value if set, zero value otherwise.
func (o *ChangeNotificationPayload) GetChangedPropertiesMap() map[string][]*string {
	if o == nil || isNil(o.ChangedPropertiesMap) {
		var ret map[string][]*string
		return ret
	}
	return o.ChangedPropertiesMap
}

// GetEmpty returns the Empty field value if set, zero value otherwise.
func (o *ChangeNotificationPayload) GetEmpty() bool {
	if o == nil || isNil(o.Empty) {
		var ret bool
		return ret
	}
	return *o.Empty
}

func (o ChangeNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ChangeNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.ChangedPropertiesMap) {
		toSerialize["changedPropertiesMap"] = o.ChangedPropertiesMap
	}
	if !isNil(o.Empty) {
		toSerialize["empty"] = o.Empty
	}
	return toSerialize, nil
}
