// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SSLCertificateExpiryReportNotification The periodic report of the SSL certificates expiring in the reporting period
type SSLCertificateExpiryReportNotification struct {
	Notification
	// The certificates in the report. Absent when the report exceeds the maximum number of entries.
	Payload *SSLCertificateExpiryNotificationPayload `json:"payload,omitempty"`
	// The start of the reporting period
	StartDate time.Time `json:"startDate"`
	// The end of the reporting period
	EndDate time.Time `json:"endDate"`
}

type _SslCertificateExpiryReportNotification SSLCertificateExpiryReportNotification

// NewSSLCertificateExpiryReportNotification returns a SSLCertificateExpiryReportNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLCertificateExpiryReportNotification(startDate time.Time, endDate time.Time, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *SSLCertificateExpiryReportNotification {
	this := SSLCertificateExpiryReportNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.StartDate = startDate
	this.EndDate = endDate
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *SSLCertificateExpiryReportNotification) GetPayload() SSLCertificateExpiryNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret SSLCertificateExpiryNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetStartDate returns the StartDate field value
func (o *SSLCertificateExpiryReportNotification) GetStartDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.StartDate
}

// GetEndDate returns the EndDate field value
func (o *SSLCertificateExpiryReportNotification) GetEndDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.EndDate
}

func (o SSLCertificateExpiryReportNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLCertificateExpiryReportNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	toSerialize["startDate"] = o.StartDate
	toSerialize["endDate"] = o.EndDate
	return toSerialize, nil
}

func (o *SSLCertificateExpiryReportNotification) UnmarshalJSON(data []byte) (err error) {
	// _SslCertificateExpiryReportNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SSLCertificateExpiryReportNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload   *SSLCertificateExpiryNotificationPayload `json:"payload,omitempty"`
		StartDate time.Time                                `json:"startDate"`
		EndDate   time.Time                                `json:"endDate"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	o.StartDate = own.StartDate
	o.EndDate = own.EndDate
	return nil
}
