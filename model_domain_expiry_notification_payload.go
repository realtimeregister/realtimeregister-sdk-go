// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// DomainExpiryNotificationPayload The payload of a DomainExpiryReportNotification
type DomainExpiryNotificationPayload struct {
	NotificationPayload
	// The domains that will be renewed automatically: their expiry date, by domain name
	RenewDomains map[string]time.Time `json:"renewDomains,omitempty"`
	// The renewal quote of each domain that will be renewed, by domain name
	RenewQuotes map[string]Quote `json:"renewQuotes,omitempty"`
	// The domains that will expire: their expiry date, by domain name
	ExpireDomains map[string]time.Time `json:"expireDomains,omitempty"`
	// The date before which each domain that will expire has to be renewed (its expiry date minus the expiry date offset of its registry), by domain name
	RenewalWindows map[string]time.Time `json:"renewalWindows,omitempty"`
	// The premium domains in the report
	PremiumDomains []string `json:"premiumDomains,omitempty"`
	// The current balance of each account of the customer, in cents, by currency
	CurrentCredit map[string]int64 `json:"currentCredit,omitempty"`
	// The estimated balance of each account of the customer at the end of the reporting period, in cents, by currency
	EstimatedCredit map[string]int64 `json:"estimatedCredit,omitempty"`
	// The total of the renewal quotes in the primary currency of the customer: a single entry, the amount in cents by currency. Null when the customer has no primary currency.
	TotalInPrimaryCurrency map[string]int64 `json:"totalInPrimaryCurrency,omitempty"`
	// Whether the estimated balance is too low to cover the renewals
	CreditCritical *bool `json:"creditCritical,omitempty"`
	// The total of the renewal quotes, in cents, by currency
	QuoteTotal map[string]int64 `json:"quoteTotal,omitempty"`
}

// NewDomainExpiryNotificationPayload returns a DomainExpiryNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainExpiryNotificationPayload() *DomainExpiryNotificationPayload {
	this := DomainExpiryNotificationPayload{}
	return &this
}

// GetRenewDomains returns the RenewDomains field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetRenewDomains() map[string]time.Time {
	if o == nil || isNil(o.RenewDomains) {
		var ret map[string]time.Time
		return ret
	}
	return o.RenewDomains
}

// GetRenewQuotes returns the RenewQuotes field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetRenewQuotes() map[string]Quote {
	if o == nil || isNil(o.RenewQuotes) {
		var ret map[string]Quote
		return ret
	}
	return o.RenewQuotes
}

// GetExpireDomains returns the ExpireDomains field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetExpireDomains() map[string]time.Time {
	if o == nil || isNil(o.ExpireDomains) {
		var ret map[string]time.Time
		return ret
	}
	return o.ExpireDomains
}

// GetRenewalWindows returns the RenewalWindows field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetRenewalWindows() map[string]time.Time {
	if o == nil || isNil(o.RenewalWindows) {
		var ret map[string]time.Time
		return ret
	}
	return o.RenewalWindows
}

// GetPremiumDomains returns the PremiumDomains field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetPremiumDomains() []string {
	if o == nil || isNil(o.PremiumDomains) {
		var ret []string
		return ret
	}
	return o.PremiumDomains
}

// GetCurrentCredit returns the CurrentCredit field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetCurrentCredit() map[string]int64 {
	if o == nil || isNil(o.CurrentCredit) {
		var ret map[string]int64
		return ret
	}
	return o.CurrentCredit
}

// GetEstimatedCredit returns the EstimatedCredit field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetEstimatedCredit() map[string]int64 {
	if o == nil || isNil(o.EstimatedCredit) {
		var ret map[string]int64
		return ret
	}
	return o.EstimatedCredit
}

// GetTotalInPrimaryCurrency returns the TotalInPrimaryCurrency field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *DomainExpiryNotificationPayload) GetTotalInPrimaryCurrency() map[string]int64 {
	if o == nil {
		var ret map[string]int64
		return ret
	}
	return o.TotalInPrimaryCurrency
}

// GetCreditCritical returns the CreditCritical field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetCreditCritical() bool {
	if o == nil || isNil(o.CreditCritical) {
		var ret bool
		return ret
	}
	return *o.CreditCritical
}

// GetQuoteTotal returns the QuoteTotal field value if set, zero value otherwise.
func (o *DomainExpiryNotificationPayload) GetQuoteTotal() map[string]int64 {
	if o == nil || isNil(o.QuoteTotal) {
		var ret map[string]int64
		return ret
	}
	return o.QuoteTotal
}

func (o DomainExpiryNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainExpiryNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.RenewDomains) {
		toSerialize["renewDomains"] = o.RenewDomains
	}
	if !isNil(o.RenewQuotes) {
		toSerialize["renewQuotes"] = o.RenewQuotes
	}
	if !isNil(o.ExpireDomains) {
		toSerialize["expireDomains"] = o.ExpireDomains
	}
	if !isNil(o.RenewalWindows) {
		toSerialize["renewalWindows"] = o.RenewalWindows
	}
	if !isNil(o.PremiumDomains) {
		toSerialize["premiumDomains"] = o.PremiumDomains
	}
	if !isNil(o.CurrentCredit) {
		toSerialize["currentCredit"] = o.CurrentCredit
	}
	if !isNil(o.EstimatedCredit) {
		toSerialize["estimatedCredit"] = o.EstimatedCredit
	}
	if o.TotalInPrimaryCurrency != nil {
		toSerialize["totalInPrimaryCurrency"] = o.TotalInPrimaryCurrency
	}
	if !isNil(o.CreditCritical) {
		toSerialize["creditCritical"] = o.CreditCritical
	}
	if !isNil(o.QuoteTotal) {
		toSerialize["quoteTotal"] = o.QuoteTotal
	}
	return toSerialize, nil
}
