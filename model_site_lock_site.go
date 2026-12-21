// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SiteLockSite A SiteLock site
type SiteLockSite struct {
	// The date the site was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the site was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The username of the account the site belongs to
	Account string `json:"account"`
	// The domain name of the site
	DomainName string `json:"domainName"`
	// The SiteLock plan of the site
	Plan string `json:"plan"`
	// The date the site is renewed
	RenewalDate time.Time `json:"renewalDate"`
	// The add-ons of the site
	AddOns []SiteLockAddOn `json:"addOns,omitempty"`
	// The customer handle the account belongs to
	Customer string `json:"customer"`
}

type _SiteLockSite SiteLockSite

// NewSiteLockSite returns a SiteLockSite with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSite(createdDate time.Time, account string, domainName string, plan string, renewalDate time.Time, customer string) *SiteLockSite {
	this := SiteLockSite{}
	this.CreatedDate = createdDate
	this.Account = account
	this.DomainName = domainName
	this.Plan = plan
	this.RenewalDate = renewalDate
	this.Customer = customer
	return &this
}

// GetCreatedDate returns the CreatedDate field value
func (o *SiteLockSite) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SiteLockSite) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetAccount returns the Account field value
func (o *SiteLockSite) GetAccount() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Account
}

// GetDomainName returns the DomainName field value
func (o *SiteLockSite) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetPlan returns the Plan field value
func (o *SiteLockSite) GetPlan() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Plan
}

// GetRenewalDate returns the RenewalDate field value
func (o *SiteLockSite) GetRenewalDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.RenewalDate
}

// GetAddOns returns the AddOns field value if set, zero value otherwise.
func (o *SiteLockSite) GetAddOns() []SiteLockAddOn {
	if o == nil || isNil(o.AddOns) {
		var ret []SiteLockAddOn
		return ret
	}
	return o.AddOns
}

// GetCustomer returns the Customer field value
func (o *SiteLockSite) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

func (o SiteLockSite) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSite) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["account"] = o.Account
	toSerialize["domainName"] = o.DomainName
	toSerialize["plan"] = o.Plan
	toSerialize["renewalDate"] = o.RenewalDate
	if !isNil(o.AddOns) {
		toSerialize["addOns"] = o.AddOns
	}
	toSerialize["customer"] = o.Customer
	return toSerialize, nil
}

func (o *SiteLockSite) UnmarshalJSON(data []byte) (err error) {
	varSiteLockSite := _SiteLockSite{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockSite)

	if err != nil {
		return err
	}

	*o = SiteLockSite(varSiteLockSite)

	return err
}
