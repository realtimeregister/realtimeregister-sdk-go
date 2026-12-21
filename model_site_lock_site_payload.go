// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SiteLockSitePayload A SiteLock site in a renewal report
type SiteLockSitePayload struct {
	// The SiteLock account of the site
	Account *string `json:"account,omitempty"`
	// The domain name of the site
	DomainName *string `json:"domainName,omitempty"`
	// The plan of the site
	Plan *string `json:"plan,omitempty"`
	// The renewal date of the site
	RenewalDate *time.Time `json:"renewalDate,omitempty"`
	// The customer the site belongs to
	Customer *string `json:"customer,omitempty"`
}

// NewSiteLockSitePayload returns a SiteLockSitePayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSitePayload() *SiteLockSitePayload {
	this := SiteLockSitePayload{}
	return &this
}

// GetAccount returns the Account field value if set, zero value otherwise.
func (o *SiteLockSitePayload) GetAccount() string {
	if o == nil || isNil(o.Account) {
		var ret string
		return ret
	}
	return *o.Account
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *SiteLockSitePayload) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// GetPlan returns the Plan field value if set, zero value otherwise.
func (o *SiteLockSitePayload) GetPlan() string {
	if o == nil || isNil(o.Plan) {
		var ret string
		return ret
	}
	return *o.Plan
}

// GetRenewalDate returns the RenewalDate field value if set, zero value otherwise.
func (o *SiteLockSitePayload) GetRenewalDate() time.Time {
	if o == nil || isNil(o.RenewalDate) {
		var ret time.Time
		return ret
	}
	return *o.RenewalDate
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SiteLockSitePayload) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

func (o SiteLockSitePayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSitePayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Account) {
		toSerialize["account"] = o.Account
	}
	if !isNil(o.DomainName) {
		toSerialize["domainName"] = o.DomainName
	}
	if !isNil(o.Plan) {
		toSerialize["plan"] = o.Plan
	}
	if !isNil(o.RenewalDate) {
		toSerialize["renewalDate"] = o.RenewalDate
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	return toSerialize, nil
}
