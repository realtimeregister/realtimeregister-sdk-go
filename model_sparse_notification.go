// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseNotification A notification.
//
// Listed below are the generic notification fields. The eventType tells which type of notification it is, and so which fields it adds and which payload it carries.
//
// The shape a `fields` selection answers with: Notification with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Notification and its guarantees back.
type SparseNotification struct {
	// The ID of the notification
	ID *int64 `json:"id,omitempty"`
	// The date the notification was fired
	FireDate *time.Time `json:"fireDate,omitempty"`
	// The date the notification was read
	ReadDate *time.Time `json:"readDate,omitempty"`
	// The date the notification was acknowledged
	AcknowledgeDate *time.Time `json:"acknowledgeDate,omitempty"`
	// The date the notification was delivered (via webhook)
	DeliveryDate *time.Time `json:"deliveryDate,omitempty"`
	// The message of the notification
	Message *string `json:"message,omitempty"`
	// The reason of the notification
	Reason *string `json:"reason,omitempty"`
	// The customer the notification belongs to
	Customer *string `json:"customer,omitempty"`
	// The ID of the process the notification was triggered from
	Process *int64 `json:"process,omitempty"`
	// The payload of the notification. Its type depends on the eventType; the schema of an event type narrows it down to that type.
	Payload *NotificationPayload `json:"payload,omitempty"`
	// The event type of the notification, which determines its notification type and payload
	EventType *string `json:"eventType,omitempty"`
	// Status detail of the subject at the time of the event
	StatusDetail *string `json:"statusDetail,omitempty"`
	// The notification type
	NotificationType *string `json:"notificationType,omitempty"`
	// Flag indicating if the notification relates to an asynchronous event. An asynchronous event is any event which was not immediately completed or an event triggered by the system.
	IsAsync *bool `json:"isAsync,omitempty"`
	// The process identifier (i.e. domain name, host name, contact handle)
	ProcessIdentifier *string `json:"processIdentifier,omitempty"`
	// The process type (i.e. domain, host, contact)
	ProcessType *string `json:"processType,omitempty"`
}

// NewSparseNotification returns a SparseNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseNotification() *SparseNotification {
	this := SparseNotification{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseNotification) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetFireDate returns the FireDate field value if set, zero value otherwise.
func (o *SparseNotification) GetFireDate() time.Time {
	if o == nil || isNil(o.FireDate) {
		var ret time.Time
		return ret
	}
	return *o.FireDate
}

// GetReadDate returns the ReadDate field value if set, zero value otherwise.
func (o *SparseNotification) GetReadDate() time.Time {
	if o == nil || isNil(o.ReadDate) {
		var ret time.Time
		return ret
	}
	return *o.ReadDate
}

// GetAcknowledgeDate returns the AcknowledgeDate field value if set, zero value otherwise.
func (o *SparseNotification) GetAcknowledgeDate() time.Time {
	if o == nil || isNil(o.AcknowledgeDate) {
		var ret time.Time
		return ret
	}
	return *o.AcknowledgeDate
}

// GetDeliveryDate returns the DeliveryDate field value if set, zero value otherwise.
func (o *SparseNotification) GetDeliveryDate() time.Time {
	if o == nil || isNil(o.DeliveryDate) {
		var ret time.Time
		return ret
	}
	return *o.DeliveryDate
}

// GetMessage returns the Message field value if set, zero value otherwise.
func (o *SparseNotification) GetMessage() string {
	if o == nil || isNil(o.Message) {
		var ret string
		return ret
	}
	return *o.Message
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *SparseNotification) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseNotification) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetProcess returns the Process field value if set, zero value otherwise.
func (o *SparseNotification) GetProcess() int64 {
	if o == nil || isNil(o.Process) {
		var ret int64
		return ret
	}
	return *o.Process
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *SparseNotification) GetPayload() NotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret NotificationPayload
		return ret
	}
	return *o.Payload
}

// GetEventType returns the EventType field value if set, zero value otherwise.
func (o *SparseNotification) GetEventType() string {
	if o == nil || isNil(o.EventType) {
		var ret string
		return ret
	}
	return *o.EventType
}

// GetStatusDetail returns the StatusDetail field value if set, zero value otherwise.
func (o *SparseNotification) GetStatusDetail() string {
	if o == nil || isNil(o.StatusDetail) {
		var ret string
		return ret
	}
	return *o.StatusDetail
}

// GetNotificationType returns the NotificationType field value if set, zero value otherwise.
func (o *SparseNotification) GetNotificationType() string {
	if o == nil || isNil(o.NotificationType) {
		var ret string
		return ret
	}
	return *o.NotificationType
}

// GetIsAsync returns the IsAsync field value if set, zero value otherwise.
func (o *SparseNotification) GetIsAsync() bool {
	if o == nil || isNil(o.IsAsync) {
		var ret bool
		return ret
	}
	return *o.IsAsync
}

// GetProcessIdentifier returns the ProcessIdentifier field value if set, zero value otherwise.
func (o *SparseNotification) GetProcessIdentifier() string {
	if o == nil || isNil(o.ProcessIdentifier) {
		var ret string
		return ret
	}
	return *o.ProcessIdentifier
}

// GetProcessType returns the ProcessType field value if set, zero value otherwise.
func (o *SparseNotification) GetProcessType() string {
	if o == nil || isNil(o.ProcessType) {
		var ret string
		return ret
	}
	return *o.ProcessType
}

func (o SparseNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.FireDate) {
		toSerialize["fireDate"] = o.FireDate
	}
	if !isNil(o.ReadDate) {
		toSerialize["readDate"] = o.ReadDate
	}
	if !isNil(o.AcknowledgeDate) {
		toSerialize["acknowledgeDate"] = o.AcknowledgeDate
	}
	if !isNil(o.DeliveryDate) {
		toSerialize["deliveryDate"] = o.DeliveryDate
	}
	if !isNil(o.Message) {
		toSerialize["message"] = o.Message
	}
	if !isNil(o.Reason) {
		toSerialize["reason"] = o.Reason
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Process) {
		toSerialize["process"] = o.Process
	}
	if !isNil(o.Payload) {
		toSerialize["payload"] = o.Payload
	}
	if !isNil(o.EventType) {
		toSerialize["eventType"] = o.EventType
	}
	if !isNil(o.StatusDetail) {
		toSerialize["statusDetail"] = o.StatusDetail
	}
	if !isNil(o.NotificationType) {
		toSerialize["notificationType"] = o.NotificationType
	}
	if !isNil(o.IsAsync) {
		toSerialize["isAsync"] = o.IsAsync
	}
	if !isNil(o.ProcessIdentifier) {
		toSerialize["processIdentifier"] = o.ProcessIdentifier
	}
	if !isNil(o.ProcessType) {
		toSerialize["processType"] = o.ProcessType
	}
	return toSerialize, nil
}
