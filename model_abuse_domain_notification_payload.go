// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// AbuseDomainNotificationPayload The payload of an AbuseDomainEvent: the abuse indicators found for the domain
type AbuseDomainNotificationPayload struct {
	NotificationPayload
	// The abuse indicators found for the domain
	Indicators []AbuseDomainNotificationIndicator `json:"indicators"`
}

type _AbuseDomainNotificationPayload AbuseDomainNotificationPayload

// NewAbuseDomainNotificationPayload returns a AbuseDomainNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAbuseDomainNotificationPayload(indicators []AbuseDomainNotificationIndicator) *AbuseDomainNotificationPayload {
	this := AbuseDomainNotificationPayload{}
	this.Indicators = indicators
	return &this
}

// GetIndicators returns the Indicators field value
func (o *AbuseDomainNotificationPayload) GetIndicators() []AbuseDomainNotificationIndicator {
	if o == nil {
		var ret []AbuseDomainNotificationIndicator
		return ret
	}

	return o.Indicators
}

func (o AbuseDomainNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AbuseDomainNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	toSerialize["indicators"] = o.Indicators
	return toSerialize, nil
}

func (o *AbuseDomainNotificationPayload) UnmarshalJSON(data []byte) (err error) {
	// _AbuseDomainNotificationPayload embeds NotificationPayload, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = AbuseDomainNotificationPayload{}
	if err = rtrUnmarshal(data, &o.NotificationPayload); err != nil {
		return err
	}
	var own struct {
		Indicators []AbuseDomainNotificationIndicator `json:"indicators"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Indicators = own.Indicators
	return nil
}
