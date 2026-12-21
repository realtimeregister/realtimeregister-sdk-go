// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// NotificationPoll The result of a notification poll
type NotificationPoll struct {
	// Total number of notifications
	Count int64 `json:"count"`
	// The polled notification
	Notification *Notification `json:"notification,omitempty"`
}

type _NotificationPoll NotificationPoll

// NewNotificationPoll returns a NotificationPoll with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNotificationPoll(count int64) *NotificationPoll {
	this := NotificationPoll{}
	this.Count = count
	return &this
}

// GetCount returns the Count field value
func (o *NotificationPoll) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Count
}

// GetNotification returns the Notification field value if set, zero value otherwise.
func (o *NotificationPoll) GetNotification() Notification {
	if o == nil || isNil(o.Notification) {
		var ret Notification
		return ret
	}
	return *o.Notification
}

func (o NotificationPoll) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NotificationPoll) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["count"] = o.Count
	if !isNil(o.Notification) {
		toSerialize["notification"] = o.Notification
	}
	return toSerialize, nil
}

func (o *NotificationPoll) UnmarshalJSON(data []byte) (err error) {
	varNotificationPoll := _NotificationPoll{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varNotificationPoll)

	if err != nil {
		return err
	}

	*o = NotificationPoll(varNotificationPoll)

	return err
}
