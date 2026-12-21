// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseSiteLockSite A SiteLock site
//
// The shape a `fields` selection answers with: SiteLockSite with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SiteLockSite and its guarantees back.
type SparseSiteLockSite struct {
	// The date the site was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the site was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The username of the account the site belongs to
	Account *string `json:"account,omitempty"`
	// The domain name of the site
	DomainName *string `json:"domainName,omitempty"`
	// The SiteLock plan of the site
	Plan *string `json:"plan,omitempty"`
	// The date the site is renewed
	RenewalDate *time.Time `json:"renewalDate,omitempty"`
	// The add-ons of the site
	AddOns []SiteLockAddOn `json:"addOns,omitempty"`
	// The customer handle the account belongs to
	Customer *string `json:"customer,omitempty"`
}

// NewSparseSiteLockSite returns a SparseSiteLockSite with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSiteLockSite() *SparseSiteLockSite {
	this := SparseSiteLockSite{}
	return &this
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetAccount returns the Account field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetAccount() string {
	if o == nil || isNil(o.Account) {
		var ret string
		return ret
	}
	return *o.Account
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// GetPlan returns the Plan field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetPlan() string {
	if o == nil || isNil(o.Plan) {
		var ret string
		return ret
	}
	return *o.Plan
}

// GetRenewalDate returns the RenewalDate field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetRenewalDate() time.Time {
	if o == nil || isNil(o.RenewalDate) {
		var ret time.Time
		return ret
	}
	return *o.RenewalDate
}

// GetAddOns returns the AddOns field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetAddOns() []SiteLockAddOn {
	if o == nil || isNil(o.AddOns) {
		var ret []SiteLockAddOn
		return ret
	}
	return o.AddOns
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseSiteLockSite) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

func (o SparseSiteLockSite) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSiteLockSite) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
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
	if !isNil(o.AddOns) {
		toSerialize["addOns"] = o.AddOns
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	return toSerialize, nil
}
