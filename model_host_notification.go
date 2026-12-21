// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// HostNotification A notification about a host
type HostNotification struct {
	Notification
	// The host name; use processIdentifier instead
	//
	// Deprecated: the api reference says so.
	HostName *string `json:"hostName,omitempty"`
}

type _HostNotification HostNotification

// NewHostNotification returns a HostNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *HostNotification {
	this := HostNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetHostName returns the HostName field value if set, zero value otherwise.
//
// Deprecated: the api reference says so (The host name; use processIdentifier instead).
func (o *HostNotification) GetHostName() string {
	if o == nil || isNil(o.HostName) {
		var ret string
		return ret
	}
	return *o.HostName
}

func (o HostNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.HostName) {
		toSerialize["hostName"] = o.HostName
	}
	return toSerialize, nil
}

func (o *HostNotification) UnmarshalJSON(data []byte) (err error) {
	// _HostNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = HostNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		HostName *string `json:"hostName,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.HostName = own.HostName
	return nil
}
