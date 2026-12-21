// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SiteLockNotification A notification about a SiteLock site
type SiteLockNotification struct {
	Notification
	// The domain name of the site
	Site *string `json:"site,omitempty"`
	// The status of the site at the time of the event, one of: `OK`, `WARNING`, `FAILED`
	SubjectStatus *string `json:"subjectStatus,omitempty"`
	// The renewal date of the site
	RenewalDate *time.Time `json:"renewalDate,omitempty"`
}

type _SiteLockNotification SiteLockNotification

// NewSiteLockNotification returns a SiteLockNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *SiteLockNotification {
	this := SiteLockNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetSite returns the Site field value if set, zero value otherwise.
func (o *SiteLockNotification) GetSite() string {
	if o == nil || isNil(o.Site) {
		var ret string
		return ret
	}
	return *o.Site
}

// GetSubjectStatus returns the SubjectStatus field value if set, zero value otherwise.
func (o *SiteLockNotification) GetSubjectStatus() string {
	if o == nil || isNil(o.SubjectStatus) {
		var ret string
		return ret
	}
	return *o.SubjectStatus
}

// GetRenewalDate returns the RenewalDate field value if set, zero value otherwise.
func (o *SiteLockNotification) GetRenewalDate() time.Time {
	if o == nil || isNil(o.RenewalDate) {
		var ret time.Time
		return ret
	}
	return *o.RenewalDate
}

func (o SiteLockNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.Site) {
		toSerialize["site"] = o.Site
	}
	if !isNil(o.SubjectStatus) {
		toSerialize["subjectStatus"] = o.SubjectStatus
	}
	if !isNil(o.RenewalDate) {
		toSerialize["renewalDate"] = o.RenewalDate
	}
	return toSerialize, nil
}

func (o *SiteLockNotification) UnmarshalJSON(data []byte) (err error) {
	// _SiteLockNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SiteLockNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Site          *string    `json:"site,omitempty"`
		SubjectStatus *string    `json:"subjectStatus,omitempty"`
		RenewalDate   *time.Time `json:"renewalDate,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Site = own.Site
	o.SubjectStatus = own.SubjectStatus
	o.RenewalDate = own.RenewalDate
	return nil
}
