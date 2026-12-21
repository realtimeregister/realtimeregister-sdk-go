// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// UpdatePriceGroupNotification A notification about a change of the price group of the customer. No longer sent; it only appears among older notifications.
type UpdatePriceGroupNotification struct {
	Notification
	// The date the price group changes
	ActionDate *time.Time `json:"actionDate,omitempty"`
}

type _UpdatePriceGroupNotification UpdatePriceGroupNotification

// NewUpdatePriceGroupNotification returns a UpdatePriceGroupNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdatePriceGroupNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *UpdatePriceGroupNotification {
	this := UpdatePriceGroupNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetActionDate returns the ActionDate field value if set, zero value otherwise.
func (o *UpdatePriceGroupNotification) GetActionDate() time.Time {
	if o == nil || isNil(o.ActionDate) {
		var ret time.Time
		return ret
	}
	return *o.ActionDate
}

// SetActionDate sets the ActionDate field.
func (o *UpdatePriceGroupNotification) SetActionDate(v time.Time) {
	o.ActionDate = &v
}

func (o UpdatePriceGroupNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdatePriceGroupNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.ActionDate) {
		toSerialize["actionDate"] = o.ActionDate
	}
	return toSerialize, nil
}

func (o *UpdatePriceGroupNotification) UnmarshalJSON(data []byte) (err error) {
	// _UpdatePriceGroupNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = UpdatePriceGroupNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		ActionDate *time.Time `json:"actionDate,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.ActionDate = own.ActionDate
	return nil
}
