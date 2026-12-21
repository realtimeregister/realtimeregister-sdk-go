// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DNSZoneNotification A notification about a DNS zone
type DNSZoneNotification struct {
	Notification
	// The DNSSEC key data, on a key rollover that is pending or failed.
	Payload *DNSZoneNotificationPayload `json:"payload,omitempty"`
	// The ID of the zone
	ZoneID int64 `json:"zoneId"`
	// The service of the zone
	Service DNSService `json:"service"`
	// The name of the zone
	Name string `json:"name"`
	// The status of the zone at the time of the event, one of: `NEW`, `OK`, `PENDING`, `COMPLETED`, `FAILED`
	SubjectStatus string `json:"subjectStatus"`
}

type _DnsZoneNotification DNSZoneNotification

// NewDNSZoneNotification returns a DNSZoneNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSZoneNotification(zoneID int64, service DNSService, name string, subjectStatus string, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *DNSZoneNotification {
	this := DNSZoneNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.ZoneID = zoneID
	this.Service = service
	this.Name = name
	this.SubjectStatus = subjectStatus
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *DNSZoneNotification) GetPayload() DNSZoneNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret DNSZoneNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetZoneID returns the ZoneID field value
func (o *DNSZoneNotification) GetZoneID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ZoneID
}

// GetService returns the Service field value
func (o *DNSZoneNotification) GetService() DNSService {
	if o == nil {
		var ret DNSService
		return ret
	}

	return o.Service
}

// GetName returns the Name field value
func (o *DNSZoneNotification) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetSubjectStatus returns the SubjectStatus field value
func (o *DNSZoneNotification) GetSubjectStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SubjectStatus
}

func (o DNSZoneNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSZoneNotification) toMap() (map[string]interface{}, error) {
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
	toSerialize["zoneId"] = o.ZoneID
	toSerialize["service"] = o.Service
	toSerialize["name"] = o.Name
	toSerialize["subjectStatus"] = o.SubjectStatus
	return toSerialize, nil
}

func (o *DNSZoneNotification) UnmarshalJSON(data []byte) (err error) {
	// _DnsZoneNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = DNSZoneNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload       *DNSZoneNotificationPayload `json:"payload,omitempty"`
		ZoneID        int64                       `json:"zoneId"`
		Service       DNSService                  `json:"service"`
		Name          string                      `json:"name"`
		SubjectStatus string                      `json:"subjectStatus"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	o.ZoneID = own.ZoneID
	o.Service = own.Service
	o.Name = own.Name
	o.SubjectStatus = own.SubjectStatus
	return nil
}
