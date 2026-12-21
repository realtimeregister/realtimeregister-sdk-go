// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseACMESubscription An ACME subscription
//
// The shape a `fields` selection answers with: ACMESubscription with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ACMESubscription and its guarantees back.
type SparseACMESubscription struct {
	// The ID of the subscription
	ID *int64 `json:"id,omitempty"`
	// The SSL provider of the subscription
	Provider *SSLProvider `json:"provider,omitempty"`
	// The customer the subscription belongs to
	Customer *string `json:"customer,omitempty"`
	// The product the subscription was created with
	Product *string `json:"product,omitempty"`
	// The organization or individual name
	Organization *string `json:"organization,omitempty"`
	// The street address
	Address *string `json:"address,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The postal or ZIP code
	PostalCode *string `json:"postalCode,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// The approver of the ACME subscription, see requiredFields/optionalFields in the SSL product metadata for usage
	Approver *CertificateApprover `json:"approver,omitempty"`
	// The date the subscription expires
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The date the subscription was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the subscription was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The validity period of the subscription in months
	Period *int32 `json:"period,omitempty"`
	// The ACME directory endpoint
	DirectoryURL *string `json:"directoryUrl,omitempty"`
	// Whether the subscription is renewed automatically
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// The date the organization validation expires, for OV and EV subscriptions
	OrgValidUntil *time.Time `json:"orgValidUntil,omitempty"`
	// The status of the subscription
	Status *ACMESubscriptionStatus `json:"status,omitempty"`
	// The domain names included in the subscription
	DomainNames []string `json:"domainNames,omitempty"`
}

// NewSparseACMESubscription returns a SparseACMESubscription with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseACMESubscription() *SparseACMESubscription {
	this := SparseACMESubscription{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetProvider() SSLProvider {
	if o == nil || isNil(o.Provider) {
		var ret SSLProvider
		return ret
	}
	return *o.Provider
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetProduct returns the Product field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetProduct() string {
	if o == nil || isNil(o.Product) {
		var ret string
		return ret
	}
	return *o.Product
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetApprover returns the Approver field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetApprover() CertificateApprover {
	if o == nil || isNil(o.Approver) {
		var ret CertificateApprover
		return ret
	}
	return *o.Approver
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// GetDirectoryURL returns the DirectoryURL field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetDirectoryURL() string {
	if o == nil || isNil(o.DirectoryURL) {
		var ret string
		return ret
	}
	return *o.DirectoryURL
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// GetOrgValidUntil returns the OrgValidUntil field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetOrgValidUntil() time.Time {
	if o == nil || isNil(o.OrgValidUntil) {
		var ret time.Time
		return ret
	}
	return *o.OrgValidUntil
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetStatus() ACMESubscriptionStatus {
	if o == nil || isNil(o.Status) {
		var ret ACMESubscriptionStatus
		return ret
	}
	return *o.Status
}

// GetDomainNames returns the DomainNames field value if set, zero value otherwise.
func (o *SparseACMESubscription) GetDomainNames() []string {
	if o == nil || isNil(o.DomainNames) {
		var ret []string
		return ret
	}
	return o.DomainNames
}

func (o SparseACMESubscription) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseACMESubscription) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Product) {
		toSerialize["product"] = o.Product
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Address) {
		toSerialize["address"] = o.Address
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.Approver) {
		toSerialize["approver"] = o.Approver
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	if !isNil(o.DirectoryURL) {
		toSerialize["directoryUrl"] = o.DirectoryURL
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.OrgValidUntil) {
		toSerialize["orgValidUntil"] = o.OrgValidUntil
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.DomainNames) {
		toSerialize["domainNames"] = o.DomainNames
	}
	return toSerialize, nil
}
