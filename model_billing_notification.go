// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// BillingNotification A notification about the balance of the account of the customer
type BillingNotification struct {
	Notification
	// Only on the notifications for the sales department; carries no fields of its own.
	Payload *StringBasedNotificationPayload `json:"payload,omitempty"`
	// The balance watermark that was reached, in cents (WatermarkReachedEvent)
	Watermark *int64 `json:"watermark,omitempty"`
	// The currency of the account
	Currency *string `json:"currency,omitempty"`
	// The balance of the account, in cents (NegativeBalanceEvent)
	Balance *int64 `json:"balance,omitempty"`
	// The date the balance of the account became negative (NegativeBalanceEvent)
	NegativeSinceDate *time.Time `json:"negativeSinceDate,omitempty"`
	// The currency of the negative balance settings
	NegativeCurrency *string `json:"negativeCurrency,omitempty"`
	// The negative balance limit of the account, in cents
	NegativeLimit *int64 `json:"negativeLimit,omitempty"`
	// The soft negative balance limit of the account, in cents
	NegativeSoftLimit *int64 `json:"negativeSoftLimit,omitempty"`
	// The number of days until the account is locked
	DaysUntilLocked *int32 `json:"daysUntilLocked,omitempty"`
}

type _BillingNotification BillingNotification

// NewBillingNotification returns a BillingNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBillingNotification(iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *BillingNotification {
	this := BillingNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	return &this
}

// GetPayload returns the Payload field value if set, zero value otherwise.
func (o *BillingNotification) GetPayload() StringBasedNotificationPayload {
	if o == nil || isNil(o.Payload) {
		var ret StringBasedNotificationPayload
		return ret
	}
	return *o.Payload
}

// GetWatermark returns the Watermark field value if set, zero value otherwise.
func (o *BillingNotification) GetWatermark() int64 {
	if o == nil || isNil(o.Watermark) {
		var ret int64
		return ret
	}
	return *o.Watermark
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *BillingNotification) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetBalance returns the Balance field value if set, zero value otherwise.
func (o *BillingNotification) GetBalance() int64 {
	if o == nil || isNil(o.Balance) {
		var ret int64
		return ret
	}
	return *o.Balance
}

// GetNegativeSinceDate returns the NegativeSinceDate field value if set, zero value otherwise.
func (o *BillingNotification) GetNegativeSinceDate() time.Time {
	if o == nil || isNil(o.NegativeSinceDate) {
		var ret time.Time
		return ret
	}
	return *o.NegativeSinceDate
}

// GetNegativeCurrency returns the NegativeCurrency field value if set, zero value otherwise.
func (o *BillingNotification) GetNegativeCurrency() string {
	if o == nil || isNil(o.NegativeCurrency) {
		var ret string
		return ret
	}
	return *o.NegativeCurrency
}

// GetNegativeLimit returns the NegativeLimit field value if set, zero value otherwise.
func (o *BillingNotification) GetNegativeLimit() int64 {
	if o == nil || isNil(o.NegativeLimit) {
		var ret int64
		return ret
	}
	return *o.NegativeLimit
}

// GetNegativeSoftLimit returns the NegativeSoftLimit field value if set, zero value otherwise.
func (o *BillingNotification) GetNegativeSoftLimit() int64 {
	if o == nil || isNil(o.NegativeSoftLimit) {
		var ret int64
		return ret
	}
	return *o.NegativeSoftLimit
}

// GetDaysUntilLocked returns the DaysUntilLocked field value if set, zero value otherwise.
func (o *BillingNotification) GetDaysUntilLocked() int32 {
	if o == nil || isNil(o.DaysUntilLocked) {
		var ret int32
		return ret
	}
	return *o.DaysUntilLocked
}

func (o BillingNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BillingNotification) toMap() (map[string]interface{}, error) {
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
	if !isNil(o.Watermark) {
		toSerialize["watermark"] = o.Watermark
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !isNil(o.Balance) {
		toSerialize["balance"] = o.Balance
	}
	if !isNil(o.NegativeSinceDate) {
		toSerialize["negativeSinceDate"] = o.NegativeSinceDate
	}
	if !isNil(o.NegativeCurrency) {
		toSerialize["negativeCurrency"] = o.NegativeCurrency
	}
	if !isNil(o.NegativeLimit) {
		toSerialize["negativeLimit"] = o.NegativeLimit
	}
	if !isNil(o.NegativeSoftLimit) {
		toSerialize["negativeSoftLimit"] = o.NegativeSoftLimit
	}
	if !isNil(o.DaysUntilLocked) {
		toSerialize["daysUntilLocked"] = o.DaysUntilLocked
	}
	return toSerialize, nil
}

func (o *BillingNotification) UnmarshalJSON(data []byte) (err error) {
	// _BillingNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = BillingNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Payload           *StringBasedNotificationPayload `json:"payload,omitempty"`
		Watermark         *int64                          `json:"watermark,omitempty"`
		Currency          *string                         `json:"currency,omitempty"`
		Balance           *int64                          `json:"balance,omitempty"`
		NegativeSinceDate *time.Time                      `json:"negativeSinceDate,omitempty"`
		NegativeCurrency  *string                         `json:"negativeCurrency,omitempty"`
		NegativeLimit     *int64                          `json:"negativeLimit,omitempty"`
		NegativeSoftLimit *int64                          `json:"negativeSoftLimit,omitempty"`
		DaysUntilLocked   *int32                          `json:"daysUntilLocked,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Payload = own.Payload
	o.Watermark = own.Watermark
	o.Currency = own.Currency
	o.Balance = own.Balance
	o.NegativeSinceDate = own.NegativeSinceDate
	o.NegativeCurrency = own.NegativeCurrency
	o.NegativeLimit = own.NegativeLimit
	o.NegativeSoftLimit = own.NegativeSoftLimit
	o.DaysUntilLocked = own.DaysUntilLocked
	return nil
}
