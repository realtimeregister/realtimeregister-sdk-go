// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ValidateContactNotificationPayload The payload of a generic Notification with eventType ValidateContactEvent
type ValidateContactNotificationPayload struct {
	NotificationPayload
	// The domains that were pending the validation of the contact when it completed
	IncludedDomains []string `json:"includedDomains,omitempty"`
}

// NewValidateContactNotificationPayload returns a ValidateContactNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidateContactNotificationPayload() *ValidateContactNotificationPayload {
	this := ValidateContactNotificationPayload{}
	return &this
}

// GetIncludedDomains returns the IncludedDomains field value if set, zero value otherwise.
func (o *ValidateContactNotificationPayload) GetIncludedDomains() []string {
	if o == nil || isNil(o.IncludedDomains) {
		var ret []string
		return ret
	}
	return o.IncludedDomains
}

func (o ValidateContactNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidateContactNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.IncludedDomains) {
		toSerialize["includedDomains"] = o.IncludedDomains
	}
	return toSerialize, nil
}
