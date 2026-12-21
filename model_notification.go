// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Notification A notification.
//
// Listed below are the generic notification fields. The eventType tells which type of notification it is, and so which fields it adds and which payload it carries.
type Notification struct {
	// The ID of the notification
	ID int64 `json:"id"`
	// The date the notification was fired
	FireDate time.Time `json:"fireDate"`
	// The date the notification was read
	ReadDate *time.Time `json:"readDate,omitempty"`
	// The date the notification was acknowledged
	AcknowledgeDate *time.Time `json:"acknowledgeDate,omitempty"`
	// The date the notification was delivered (via webhook)
	DeliveryDate *time.Time `json:"deliveryDate,omitempty"`
	// The message of the notification
	Message string `json:"message"`
	// The reason of the notification
	Reason *string `json:"reason,omitempty"`
	// The customer the notification belongs to
	Customer *string `json:"customer,omitempty"`
	// The ID of the process the notification was triggered from
	Process *int64 `json:"process,omitempty"`
	// The payload of the notification. Its type depends on the eventType; the schema of an event type narrows it down to that type.
	Payload *NotificationPayload `json:"payload,omitempty"`
	// The event type of the notification, which determines its notification type and payload
	EventType string `json:"eventType"`
	// Status detail of the subject at the time of the event
	StatusDetail *string `json:"statusDetail,omitempty"`
	// The notification type
	NotificationType string `json:"notificationType"`
	// Flag indicating if the notification relates to an asynchronous event. An asynchronous event is any event which was not immediately completed or an event triggered by the system.
	IsAsync bool `json:"isAsync"`
	// The process identifier (i.e. domain name, host name, contact handle)
	ProcessIdentifier *string `json:"processIdentifier,omitempty"`
	// The process type (i.e. domain, host, contact)
	ProcessType *string `json:"processType,omitempty"`
	// the json this was read from, for Concrete() - the fields of the type the
	// eventType names are not on this one
	rtrRaw json.RawMessage
}

type _Notification Notification

// NewNotification returns a Notification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *Notification {
	this := Notification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetID returns the ID field value
func (o *Notification) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetFireDate returns the FireDate field value
func (o *Notification) GetFireDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.FireDate
}

// GetReadDate returns the ReadDate field value if set, zero value otherwise.
func (o *Notification) GetReadDate() time.Time {
	if o == nil || isNil(o.ReadDate) {
		var ret time.Time
		return ret
	}
	return *o.ReadDate
}

// GetAcknowledgeDate returns the AcknowledgeDate field value if set, zero value otherwise.
func (o *Notification) GetAcknowledgeDate() time.Time {
	if o == nil || isNil(o.AcknowledgeDate) {
		var ret time.Time
		return ret
	}
	return *o.AcknowledgeDate
}

// GetDeliveryDate returns the DeliveryDate field value if set, zero value otherwise.
func (o *Notification) GetDeliveryDate() time.Time {
	if o == nil || isNil(o.DeliveryDate) {
		var ret time.Time
		return ret
	}
	return *o.DeliveryDate
}

// GetMessage returns the Message field value
func (o *Notification) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Message
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *Notification) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *Notification) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetProcess returns the Process field value if set, zero value otherwise.
func (o *Notification) GetProcess() int64 {
	if o == nil || isNil(o.Process) {
		var ret int64
		return ret
	}
	return *o.Process
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *Notification) GetPayload() NotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret NotificationPayload
		return ret
	}
	return *o.Payload
}

// GetEventType returns the EventType field value
func (o *Notification) GetEventType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.EventType
}

// GetStatusDetail returns the StatusDetail field value if set, zero value otherwise.
func (o *Notification) GetStatusDetail() string {
	if o == nil || isNil(o.StatusDetail) {
		var ret string
		return ret
	}
	return *o.StatusDetail
}

// GetNotificationType returns the NotificationType field value
func (o *Notification) GetNotificationType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.NotificationType
}

// GetIsAsync returns the IsAsync field value
func (o *Notification) GetIsAsync() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.IsAsync
}

// GetProcessIdentifier returns the ProcessIdentifier field value if set, zero value otherwise.
func (o *Notification) GetProcessIdentifier() string {
	if o == nil || isNil(o.ProcessIdentifier) {
		var ret string
		return ret
	}
	return *o.ProcessIdentifier
}

// GetProcessType returns the ProcessType field value if set, zero value otherwise.
func (o *Notification) GetProcessType() string {
	if o == nil || isNil(o.ProcessType) {
		var ret string
		return ret
	}
	return *o.ProcessType
}

func (o Notification) MarshalJSON() ([]byte, error) {
	// one read from the api is written as it was sent: the fields of the type its
	// eventType names are not on this one, and toMap would leave them out
	if o.rtrRaw != nil {
		return o.rtrRaw, nil
	}
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Notification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["fireDate"] = o.FireDate
	if !isNil(o.ReadDate) {
		toSerialize["readDate"] = o.ReadDate
	}
	if !isNil(o.AcknowledgeDate) {
		toSerialize["acknowledgeDate"] = o.AcknowledgeDate
	}
	if !isNil(o.DeliveryDate) {
		toSerialize["deliveryDate"] = o.DeliveryDate
	}
	toSerialize["message"] = o.Message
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
	toSerialize["eventType"] = o.EventType
	if !isNil(o.StatusDetail) {
		toSerialize["statusDetail"] = o.StatusDetail
	}
	toSerialize["notificationType"] = o.NotificationType
	toSerialize["isAsync"] = o.IsAsync
	if !isNil(o.ProcessIdentifier) {
		toSerialize["processIdentifier"] = o.ProcessIdentifier
	}
	if !isNil(o.ProcessType) {
		toSerialize["processType"] = o.ProcessType
	}
	return toSerialize, nil
}

func (o *Notification) UnmarshalJSON(data []byte) (err error) {
	varNotification := _Notification{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varNotification)

	if err != nil {
		return err
	}

	*o = Notification(varNotification)
	// a copy: data is the decoder's buffer, not this value's to keep
	o.rtrRaw = append(json.RawMessage(nil), data...)

	return err
}

// AnyNotification is a *Notification, or a pointer to a type that extends it: what
// Concrete returns, for a type switch.
type AnyNotification interface {
	rtrNotification() *Notification
}

func (o *Notification) rtrNotification() *Notification {
	return o
}

// Concrete returns the Notification as the type its eventType names, for a type
// switch: a *Notification for a value that names Notification itself, for one this client
// does not know yet (a type the api adds later still reads), and for one built in code
// rather than read from the api.
func (o *Notification) Concrete() (AnyNotification, error) {
	if o == nil || o.rtrRaw == nil {
		return o, nil
	}
	var concrete AnyNotification
	switch o.GetEventType() {
	case "ACMESubscriptionExpiryReportEvent":
		concrete = &ACMESubscriptionExpiryReportNotification{}
	case "AbuseDomainEvent":
		concrete = &AbuseDomainNotification{}
	case "AutoDeleteDomainEvent":
		concrete = &DomainNotification{}
	case "AutoDeleteDomainFailedEvent":
		concrete = &DomainNotification{}
	case "AutoRenewDomainFailedEvent":
		concrete = &DomainNotification{}
	case "AutoUpdateDomainEvent":
		concrete = &AutoUpdateDomainNotification{}
	case "ChargeCustomerEvent":
		concrete = &ChargeCustomerNotification{}
	case "CreateACMESubscriptionEvent":
		concrete = &ACMESubscriptionNotification{}
	case "CreateDomainEvent":
		concrete = &CreateDomainNotification{}
	case "CreateHostEvent":
		concrete = &HostNotification{}
	case "CreateSiteLockSiteEvent":
		concrete = &SiteLockNotification{}
	case "CreateZoneEvent":
		concrete = &DNSZoneNotification{}
	case "DTSDomainStatusChangedEvent":
		concrete = &DomainNotification{}
	case "DeleteACMESubscriptionEvent":
		concrete = &ACMESubscriptionNotification{}
	case "DeleteDomainEvent":
		concrete = &DomainNotification{}
	case "DeleteHostEvent":
		concrete = &HostNotification{}
	case "DeleteSiteLockSiteEvent":
		concrete = &SiteLockNotification{}
	case "DepositEvent":
		concrete = &BillingNotification{}
	case "DnsZoneKeyRolloverEvent":
		concrete = &DNSZoneNotification{}
	case "DomainExpiryReportEvent":
		concrete = &DomainExpiryReportNotification{}
	case "InvalidBrandEvent":
		concrete = &InvalidBrandNotification{}
	case "NegativeBalanceEvent":
		concrete = &BillingNotification{}
	case "NegativeBalanceGrantedEvent":
		concrete = &BillingNotification{}
	case "PremiumDomainChangePriceEvent":
		concrete = &PremiumDomainChangePriceNotification{}
	case "ProviderBalanceEvent":
		concrete = &ProviderBalanceNotification{}
	case "RefundBillableEvent":
		concrete = &RefundBillableNotification{}
	case "RegistryNotifyEvent":
		concrete = &ProviderNotification{}
	case "RenewACMESubscriptionEvent":
		concrete = &ACMESubscriptionNotification{}
	case "RenewDomainEvent":
		concrete = &RenewDomainNotification{}
	case "RenewSiteLockSiteEvent":
		concrete = &SiteLockNotification{}
	case "RenewSiteLockSiteFailedEvent":
		concrete = &SiteLockNotification{}
	case "RequestCertificateEvent":
		concrete = &SSLCertificateNotification{}
	case "RestoreDomainEvent":
		concrete = &DomainNotification{}
	case "RevokeCertificateEvent":
		concrete = &SSLCertificateNotification{}
	case "SSLCertificateExpiryReportEvent":
		concrete = &SSLCertificateExpiryReportNotification{}
	case "SiteLockSiteRenewalReportEvent":
		concrete = &SiteLockSiteRenewalReportNotification{}
	case "SyncDomainEvent":
		concrete = &SyncDomainNotification{}
	case "SyncHostEvent":
		concrete = &SyncHostNotification{}
	case "TransferDomainEvent":
		concrete = &TransferDomainNotification{}
	case "UpdateACMESubscriptionEvent":
		concrete = &ACMESubscriptionNotification{}
	case "UpdateContactEvent":
		concrete = &UpdateContactNotification{}
	case "UpdateCustomerEvent":
		concrete = &UpdateCustomerNotification{}
	case "UpdateDomainEvent":
		concrete = &DomainNotification{}
	case "UpdateHostEvent":
		concrete = &HostNotification{}
	case "UpdateSiteLockSiteEvent":
		concrete = &SiteLockNotification{}
	case "UpdateUserEvent":
		concrete = &UpdateUserNotification{}
	case "UpdateZoneEvent":
		concrete = &DNSZoneNotification{}
	case "UserPasswordResetEvent":
		concrete = &UserPasswordResetNotification{}
	case "ValidateACMESubscriptionEvent":
		concrete = &ACMESubscriptionNotification{}
	case "ValidateContactEvent":
		concrete = &ValidateContactNotification{}
	case "WatermarkReachedEvent":
		concrete = &BillingNotification{}
	case "IcannRdeDepositNotification":
		concrete = &ICANNRDEDepositNotification{}
	case "NotificationReport":
		concrete = &NotificationReport{}
	case "UpdatePriceGroupNotification":
		concrete = &UpdatePriceGroupNotification{}
	default:
		return o, nil
	}
	if err := rtrUnmarshal(o.rtrRaw, concrete); err != nil {
		return nil, err
	}
	return concrete, nil
}
