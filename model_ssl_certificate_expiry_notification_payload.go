// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SSLCertificateExpiryNotificationPayload The payload of an SSLCertificateExpiryReportNotification
type SSLCertificateExpiryNotificationPayload struct {
	NotificationPayload
	// The certificates that will expire
	ExpireCertificates []SSLCertificatePayload `json:"expireCertificates,omitempty"`
	// The maximum validity period of a certificate issued today, in days
	RemainingDays *int32 `json:"remainingDays,omitempty"`
}

// NewSSLCertificateExpiryNotificationPayload returns a SSLCertificateExpiryNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLCertificateExpiryNotificationPayload() *SSLCertificateExpiryNotificationPayload {
	this := SSLCertificateExpiryNotificationPayload{}
	return &this
}

// GetExpireCertificates returns the ExpireCertificates field value if set, zero value otherwise.
func (o *SSLCertificateExpiryNotificationPayload) GetExpireCertificates() []SSLCertificatePayload {
	if o == nil || isNil(o.ExpireCertificates) {
		var ret []SSLCertificatePayload
		return ret
	}
	return o.ExpireCertificates
}

// GetRemainingDays returns the RemainingDays field value if set, zero value otherwise.
func (o *SSLCertificateExpiryNotificationPayload) GetRemainingDays() int32 {
	if o == nil || isNil(o.RemainingDays) {
		var ret int32
		return ret
	}
	return *o.RemainingDays
}

func (o SSLCertificateExpiryNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLCertificateExpiryNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.ExpireCertificates) {
		toSerialize["expireCertificates"] = o.ExpireCertificates
	}
	if !isNil(o.RemainingDays) {
		toSerialize["remainingDays"] = o.RemainingDays
	}
	return toSerialize, nil
}
