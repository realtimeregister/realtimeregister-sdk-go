// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// DNSZoneNotificationPayload The payload of a DNSZoneNotification
type DNSZoneNotificationPayload struct {
	NotificationPayload
	// The DNSSEC key data of the zone
	KeyData []KeyData `json:"keyData,omitempty"`
}

// NewDNSZoneNotificationPayload returns a DNSZoneNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSZoneNotificationPayload() *DNSZoneNotificationPayload {
	this := DNSZoneNotificationPayload{}
	return &this
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *DNSZoneNotificationPayload) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

func (o DNSZoneNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSZoneNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	return toSerialize, nil
}
