// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SiteLockSiteRenewalReportNotification The periodic report of the SiteLock sites renewing in the reporting period
type SiteLockSiteRenewalReportNotification struct {
	SiteLockNotification
	// The sites in the report. Absent when the report exceeds the maximum number of entries.
	Payload *SiteLockSiteRenewalNotificationPayload `json:"payload,omitempty"`
	// The start of the reporting period
	StartDate time.Time `json:"startDate"`
	// The end of the reporting period
	EndDate time.Time `json:"endDate"`
}

type _SiteLockSiteRenewalReportNotification SiteLockSiteRenewalReportNotification

// NewSiteLockSiteRenewalReportNotification returns a SiteLockSiteRenewalReportNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSiteRenewalReportNotification(startDate time.Time, endDate time.Time, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *SiteLockSiteRenewalReportNotification {
	this := SiteLockSiteRenewalReportNotification{}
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
func (o *SiteLockSiteRenewalReportNotification) GetPayload() SiteLockSiteRenewalNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret SiteLockSiteRenewalNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetStartDate returns the StartDate field value
func (o *SiteLockSiteRenewalReportNotification) GetStartDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.StartDate
}

// GetEndDate returns the EndDate field value
func (o *SiteLockSiteRenewalReportNotification) GetEndDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.EndDate
}

func (o SiteLockSiteRenewalReportNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSiteRenewalReportNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSiteLockNotification, errSiteLockNotification := json.Marshal(o.SiteLockNotification)
	if errSiteLockNotification != nil {
		return map[string]interface{}{}, errSiteLockNotification
	}
	errSiteLockNotification = json.Unmarshal([]byte(serializedSiteLockNotification), &toSerialize)
	if errSiteLockNotification != nil {
		return map[string]interface{}{}, errSiteLockNotification
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	toSerialize["startDate"] = o.StartDate
	toSerialize["endDate"] = o.EndDate
	return toSerialize, nil
}

func (o *SiteLockSiteRenewalReportNotification) UnmarshalJSON(data []byte) (err error) {
	// _SiteLockSiteRenewalReportNotification embeds SiteLockNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SiteLockSiteRenewalReportNotification{}
	if err = rtrUnmarshal(data, &o.SiteLockNotification); err != nil {
		return err
	}
	var own struct {
		Payload   *SiteLockSiteRenewalNotificationPayload `json:"payload,omitempty"`
		StartDate time.Time                               `json:"startDate"`
		EndDate   time.Time                               `json:"endDate"`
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
