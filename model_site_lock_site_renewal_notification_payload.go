// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SiteLockSiteRenewalNotificationPayload The payload of a SiteLockSiteRenewalReportNotification
type SiteLockSiteRenewalNotificationPayload struct {
	NotificationPayload
	// The sites that will be renewed, by domain name
	RenewSites map[string]SiteLockSitePayload `json:"renewSites,omitempty"`
	// The renewal quote of each site that will be renewed, by domain name
	RenewQuotes map[string]Quote `json:"renewQuotes,omitempty"`
	// The current balance of each account of the customer, in cents, by currency
	CurrentCredit map[string]int64 `json:"currentCredit,omitempty"`
	// The total of the renewal quotes, in cents, by currency
	QuoteTotal map[string]int64 `json:"quoteTotal,omitempty"`
}

// NewSiteLockSiteRenewalNotificationPayload returns a SiteLockSiteRenewalNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSiteRenewalNotificationPayload() *SiteLockSiteRenewalNotificationPayload {
	this := SiteLockSiteRenewalNotificationPayload{}
	return &this
}

// GetRenewSites returns the RenewSites field value if set, zero value otherwise.
func (o *SiteLockSiteRenewalNotificationPayload) GetRenewSites() map[string]SiteLockSitePayload {
	if o == nil || isNil(o.RenewSites) {
		var ret map[string]SiteLockSitePayload
		return ret
	}
	return o.RenewSites
}

// GetRenewQuotes returns the RenewQuotes field value if set, zero value otherwise.
func (o *SiteLockSiteRenewalNotificationPayload) GetRenewQuotes() map[string]Quote {
	if o == nil || isNil(o.RenewQuotes) {
		var ret map[string]Quote
		return ret
	}
	return o.RenewQuotes
}

// GetCurrentCredit returns the CurrentCredit field value if set, zero value otherwise.
func (o *SiteLockSiteRenewalNotificationPayload) GetCurrentCredit() map[string]int64 {
	if o == nil || isNil(o.CurrentCredit) {
		var ret map[string]int64
		return ret
	}
	return o.CurrentCredit
}

// GetQuoteTotal returns the QuoteTotal field value if set, zero value otherwise.
func (o *SiteLockSiteRenewalNotificationPayload) GetQuoteTotal() map[string]int64 {
	if o == nil || isNil(o.QuoteTotal) {
		var ret map[string]int64
		return ret
	}
	return o.QuoteTotal
}

func (o SiteLockSiteRenewalNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSiteRenewalNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.RenewSites) {
		toSerialize["renewSites"] = o.RenewSites
	}
	if !isNil(o.RenewQuotes) {
		toSerialize["renewQuotes"] = o.RenewQuotes
	}
	if !isNil(o.CurrentCredit) {
		toSerialize["currentCredit"] = o.CurrentCredit
	}
	if !isNil(o.QuoteTotal) {
		toSerialize["quoteTotal"] = o.QuoteTotal
	}
	return toSerialize, nil
}
