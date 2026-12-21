// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// InvalidBrandNotificationReportPayload The payload of a generic Notification with eventType InvalidBrandEvent
type InvalidBrandNotificationReportPayload struct {
	NotificationPayload
	// The brands with an invalid SPF record: the date the problem was first seen, by brand
	InvalidSPF map[string]time.Time `json:"invalidSpf,omitempty"`
	// The brands with an invalid DKIM record: the date the problem was first seen, by brand
	InvalidDKIM map[string]time.Time `json:"invalidDkim,omitempty"`
	// The brands whose email domain has no MX, A or AAAA record: the date the problem was first seen, by brand
	MissingMailRecord map[string]time.Time `json:"missingMailRecord,omitempty"`
	// The brands whose email settings were reset
	ResetEmail []string `json:"resetEmail,omitempty"`
	// Whether the report has no entries
	Empty *bool `json:"empty,omitempty"`
}

// NewInvalidBrandNotificationReportPayload returns a InvalidBrandNotificationReportPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInvalidBrandNotificationReportPayload() *InvalidBrandNotificationReportPayload {
	this := InvalidBrandNotificationReportPayload{}
	return &this
}

// GetInvalidSPF returns the InvalidSPF field value if set, zero value otherwise.
func (o *InvalidBrandNotificationReportPayload) GetInvalidSPF() map[string]time.Time {
	if o == nil || isNil(o.InvalidSPF) {
		var ret map[string]time.Time
		return ret
	}
	return o.InvalidSPF
}

// GetInvalidDKIM returns the InvalidDKIM field value if set, zero value otherwise.
func (o *InvalidBrandNotificationReportPayload) GetInvalidDKIM() map[string]time.Time {
	if o == nil || isNil(o.InvalidDKIM) {
		var ret map[string]time.Time
		return ret
	}
	return o.InvalidDKIM
}

// GetMissingMailRecord returns the MissingMailRecord field value if set, zero value otherwise.
func (o *InvalidBrandNotificationReportPayload) GetMissingMailRecord() map[string]time.Time {
	if o == nil || isNil(o.MissingMailRecord) {
		var ret map[string]time.Time
		return ret
	}
	return o.MissingMailRecord
}

// GetResetEmail returns the ResetEmail field value if set, zero value otherwise.
func (o *InvalidBrandNotificationReportPayload) GetResetEmail() []string {
	if o == nil || isNil(o.ResetEmail) {
		var ret []string
		return ret
	}
	return o.ResetEmail
}

// GetEmpty returns the Empty field value if set, zero value otherwise.
func (o *InvalidBrandNotificationReportPayload) GetEmpty() bool {
	if o == nil || isNil(o.Empty) {
		var ret bool
		return ret
	}
	return *o.Empty
}

func (o InvalidBrandNotificationReportPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InvalidBrandNotificationReportPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.InvalidSPF) {
		toSerialize["invalidSpf"] = o.InvalidSPF
	}
	if !isNil(o.InvalidDKIM) {
		toSerialize["invalidDkim"] = o.InvalidDKIM
	}
	if !isNil(o.MissingMailRecord) {
		toSerialize["missingMailRecord"] = o.MissingMailRecord
	}
	if !isNil(o.ResetEmail) {
		toSerialize["resetEmail"] = o.ResetEmail
	}
	if !isNil(o.Empty) {
		toSerialize["empty"] = o.Empty
	}
	return toSerialize, nil
}
