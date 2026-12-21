// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// NotificationReportPayload The payload of a NotificationReport
type NotificationReportPayload struct {
	NotificationPayload
	// The mails that failed: the reason, by domain name
	Failed map[string]string `json:"failed,omitempty"`
	// The number of mails sent
	Total *int32 `json:"total,omitempty"`
	// The number of mails that succeeded
	TotalSucceeded *int32 `json:"totalSucceeded,omitempty"`
	// The number of mails that failed
	TotalFailed *int32 `json:"totalFailed,omitempty"`
}

// NewNotificationReportPayload returns a NotificationReportPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNotificationReportPayload() *NotificationReportPayload {
	this := NotificationReportPayload{}
	return &this
}

// GetFailed returns the Failed field value if set, zero value otherwise.
func (o *NotificationReportPayload) GetFailed() map[string]string {
	if o == nil || isNil(o.Failed) {
		var ret map[string]string
		return ret
	}
	return o.Failed
}

// SetFailed sets the Failed field.
func (o *NotificationReportPayload) SetFailed(v map[string]string) {
	o.Failed = v
}

// GetTotal returns the Total field value if set, zero value otherwise.
func (o *NotificationReportPayload) GetTotal() int32 {
	if o == nil || isNil(o.Total) {
		var ret int32
		return ret
	}
	return *o.Total
}

// SetTotal sets the Total field.
func (o *NotificationReportPayload) SetTotal(v int32) {
	o.Total = &v
}

// GetTotalSucceeded returns the TotalSucceeded field value if set, zero value otherwise.
func (o *NotificationReportPayload) GetTotalSucceeded() int32 {
	if o == nil || isNil(o.TotalSucceeded) {
		var ret int32
		return ret
	}
	return *o.TotalSucceeded
}

// SetTotalSucceeded sets the TotalSucceeded field.
func (o *NotificationReportPayload) SetTotalSucceeded(v int32) {
	o.TotalSucceeded = &v
}

// GetTotalFailed returns the TotalFailed field value if set, zero value otherwise.
func (o *NotificationReportPayload) GetTotalFailed() int32 {
	if o == nil || isNil(o.TotalFailed) {
		var ret int32
		return ret
	}
	return *o.TotalFailed
}

// SetTotalFailed sets the TotalFailed field.
func (o *NotificationReportPayload) SetTotalFailed(v int32) {
	o.TotalFailed = &v
}

func (o NotificationReportPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NotificationReportPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.Failed) {
		toSerialize["failed"] = o.Failed
	}
	if !isNil(o.Total) {
		toSerialize["total"] = o.Total
	}
	if !isNil(o.TotalSucceeded) {
		toSerialize["totalSucceeded"] = o.TotalSucceeded
	}
	if !isNil(o.TotalFailed) {
		toSerialize["totalFailed"] = o.TotalFailed
	}
	return toSerialize, nil
}
