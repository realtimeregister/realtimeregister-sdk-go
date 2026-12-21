// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ACMESubscription An ACME subscription
type ACMESubscription struct {
	// The ID of the subscription
	ID int64 `json:"id"`
	// The SSL provider of the subscription
	Provider *SSLProvider `json:"provider,omitempty"`
	// The customer the subscription belongs to
	Customer *string `json:"customer,omitempty"`
	// The product the subscription was created with
	Product string `json:"product"`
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
	ExpiryDate time.Time `json:"expiryDate"`
	// The date the subscription was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the subscription was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The validity period of the subscription in months
	Period int32 `json:"period"`
	// The ACME directory endpoint
	DirectoryURL string `json:"directoryUrl"`
	// Whether the subscription is renewed automatically
	AutoRenew bool `json:"autoRenew"`
	// The date the organization validation expires, for OV and EV subscriptions
	OrgValidUntil *time.Time `json:"orgValidUntil,omitempty"`
	// The status of the subscription
	Status ACMESubscriptionStatus `json:"status"`
	// The domain names included in the subscription
	DomainNames []string `json:"domainNames,omitempty"`
}

type _AcmeSubscription ACMESubscription

// NewACMESubscription returns a ACMESubscription with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMESubscription(iD int64, product string, expiryDate time.Time, createdDate time.Time, period int32, directoryURL string, autoRenew bool, status ACMESubscriptionStatus) *ACMESubscription {
	this := ACMESubscription{}
	this.ID = iD
	this.Product = product
	this.ExpiryDate = expiryDate
	this.CreatedDate = createdDate
	this.Period = period
	this.DirectoryURL = directoryURL
	this.AutoRenew = autoRenew
	this.Status = status
	return &this
}

// GetID returns the ID field value
func (o *ACMESubscription) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *ACMESubscription) GetProvider() SSLProvider {
	if o == nil || isNil(o.Provider) {
		var ret SSLProvider
		return ret
	}
	return *o.Provider
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *ACMESubscription) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetProduct returns the Product field value
func (o *ACMESubscription) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *ACMESubscription) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *ACMESubscription) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *ACMESubscription) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *ACMESubscription) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *ACMESubscription) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *ACMESubscription) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetApprover returns the Approver field value if set, zero value otherwise.
func (o *ACMESubscription) GetApprover() CertificateApprover {
	if o == nil || isNil(o.Approver) {
		var ret CertificateApprover
		return ret
	}
	return *o.Approver
}

// GetExpiryDate returns the ExpiryDate field value
func (o *ACMESubscription) GetExpiryDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.ExpiryDate
}

// GetCreatedDate returns the CreatedDate field value
func (o *ACMESubscription) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *ACMESubscription) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetPeriod returns the Period field value
func (o *ACMESubscription) GetPeriod() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Period
}

// GetDirectoryURL returns the DirectoryURL field value
func (o *ACMESubscription) GetDirectoryURL() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DirectoryURL
}

// GetAutoRenew returns the AutoRenew field value
func (o *ACMESubscription) GetAutoRenew() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.AutoRenew
}

// GetOrgValidUntil returns the OrgValidUntil field value if set, zero value otherwise.
func (o *ACMESubscription) GetOrgValidUntil() time.Time {
	if o == nil || isNil(o.OrgValidUntil) {
		var ret time.Time
		return ret
	}
	return *o.OrgValidUntil
}

// GetStatus returns the Status field value
func (o *ACMESubscription) GetStatus() ACMESubscriptionStatus {
	if o == nil {
		var ret ACMESubscriptionStatus
		return ret
	}

	return o.Status
}

// GetDomainNames returns the DomainNames field value if set, zero value otherwise.
func (o *ACMESubscription) GetDomainNames() []string {
	if o == nil || isNil(o.DomainNames) {
		var ret []string
		return ret
	}
	return o.DomainNames
}

func (o ACMESubscription) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMESubscription) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	toSerialize["product"] = o.Product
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
	toSerialize["expiryDate"] = o.ExpiryDate
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["period"] = o.Period
	toSerialize["directoryUrl"] = o.DirectoryURL
	toSerialize["autoRenew"] = o.AutoRenew
	if !isNil(o.OrgValidUntil) {
		toSerialize["orgValidUntil"] = o.OrgValidUntil
	}
	toSerialize["status"] = o.Status
	if !isNil(o.DomainNames) {
		toSerialize["domainNames"] = o.DomainNames
	}
	return toSerialize, nil
}

func (o *ACMESubscription) UnmarshalJSON(data []byte) (err error) {
	varAcmeSubscription := _AcmeSubscription{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAcmeSubscription)

	if err != nil {
		return err
	}

	*o = ACMESubscription(varAcmeSubscription)

	return err
}
