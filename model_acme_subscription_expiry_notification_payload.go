// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ACMESubscriptionExpiryNotificationPayload The payload of an ACMESubscriptionExpiryReportNotification
type ACMESubscriptionExpiryNotificationPayload struct {
	NotificationPayload
	// The subscriptions that will be renewed automatically
	RenewSubscriptions []ACMESubscriptionPayload `json:"renewSubscriptions,omitempty"`
	// The renewal quote of each subscription that will be renewed, by subscription ID
	RenewQuotes map[string]Quote `json:"renewQuotes,omitempty"`
	// The subscriptions that will expire
	ExpireSubscriptions []ACMESubscriptionPayload `json:"expireSubscriptions,omitempty"`
	// The current balance of each account of the customer, in cents, by currency
	CurrentCredit map[string]int64 `json:"currentCredit,omitempty"`
	// The total of the renewal quotes, in cents, by currency
	QuoteTotal map[string]int64 `json:"quoteTotal,omitempty"`
}

// NewACMESubscriptionExpiryNotificationPayload returns a ACMESubscriptionExpiryNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMESubscriptionExpiryNotificationPayload() *ACMESubscriptionExpiryNotificationPayload {
	this := ACMESubscriptionExpiryNotificationPayload{}
	return &this
}

// GetRenewSubscriptions returns the RenewSubscriptions field value if set, zero value otherwise.
func (o *ACMESubscriptionExpiryNotificationPayload) GetRenewSubscriptions() []ACMESubscriptionPayload {
	if o == nil || isNil(o.RenewSubscriptions) {
		var ret []ACMESubscriptionPayload
		return ret
	}
	return o.RenewSubscriptions
}

// GetRenewQuotes returns the RenewQuotes field value if set, zero value otherwise.
func (o *ACMESubscriptionExpiryNotificationPayload) GetRenewQuotes() map[string]Quote {
	if o == nil || isNil(o.RenewQuotes) {
		var ret map[string]Quote
		return ret
	}
	return o.RenewQuotes
}

// GetExpireSubscriptions returns the ExpireSubscriptions field value if set, zero value otherwise.
func (o *ACMESubscriptionExpiryNotificationPayload) GetExpireSubscriptions() []ACMESubscriptionPayload {
	if o == nil || isNil(o.ExpireSubscriptions) {
		var ret []ACMESubscriptionPayload
		return ret
	}
	return o.ExpireSubscriptions
}

// GetCurrentCredit returns the CurrentCredit field value if set, zero value otherwise.
func (o *ACMESubscriptionExpiryNotificationPayload) GetCurrentCredit() map[string]int64 {
	if o == nil || isNil(o.CurrentCredit) {
		var ret map[string]int64
		return ret
	}
	return o.CurrentCredit
}

// GetQuoteTotal returns the QuoteTotal field value if set, zero value otherwise.
func (o *ACMESubscriptionExpiryNotificationPayload) GetQuoteTotal() map[string]int64 {
	if o == nil || isNil(o.QuoteTotal) {
		var ret map[string]int64
		return ret
	}
	return o.QuoteTotal
}

func (o ACMESubscriptionExpiryNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMESubscriptionExpiryNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.RenewSubscriptions) {
		toSerialize["renewSubscriptions"] = o.RenewSubscriptions
	}
	if !isNil(o.RenewQuotes) {
		toSerialize["renewQuotes"] = o.RenewQuotes
	}
	if !isNil(o.ExpireSubscriptions) {
		toSerialize["expireSubscriptions"] = o.ExpireSubscriptions
	}
	if !isNil(o.CurrentCredit) {
		toSerialize["currentCredit"] = o.CurrentCredit
	}
	if !isNil(o.QuoteTotal) {
		toSerialize["quoteTotal"] = o.QuoteTotal
	}
	return toSerialize, nil
}
