// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SSLCertificatePayload An SSL certificate in an expiry report
type SSLCertificatePayload struct {
	// The ID of the certificate
	ID *int64 `json:"id,omitempty"`
	// The validation type of the certificate
	ValidationType *SSLValidationType `json:"validationType,omitempty"`
	// The type of the certificate
	CertificateType *CertificateType `json:"certificateType,omitempty"`
	// The product of the certificate
	Product *string `json:"product,omitempty"`
	// The domain name of the certificate
	DomainName *string `json:"domainName,omitempty"`
	// The organization of the certificate
	Organization *string `json:"organization,omitempty"`
	// The address lines of the organization
	AddressLine []string `json:"addressLine,omitempty"`
	// The city of the organization
	City *string `json:"city,omitempty"`
	// The state of the organization
	State *string `json:"state,omitempty"`
	// The postal code of the organization
	PostalCode *string `json:"postalCode,omitempty"`
	// The ISO 3166-1 alpha-2 country code of the organization
	Country *string `json:"country,omitempty"`
	// The additional properties of the certificate
	Properties map[string]string `json:"properties,omitempty"`
	// The ID of the certificate at the provider
	ProviderID *string `json:"providerId,omitempty"`
	// The end of the validity period of the certificate
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The start of the validity period of the certificate
	StartDate *time.Time `json:"startDate,omitempty"`
	// The end of the subscription of the certificate
	SubscriptionEndDate *time.Time `json:"subscriptionEndDate,omitempty"`
}

// NewSSLCertificatePayload returns a SSLCertificatePayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLCertificatePayload() *SSLCertificatePayload {
	this := SSLCertificatePayload{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetValidationType returns the ValidationType field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetValidationType() SSLValidationType {
	if o == nil || isNil(o.ValidationType) {
		var ret SSLValidationType
		return ret
	}
	return *o.ValidationType
}

// GetCertificateType returns the CertificateType field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetCertificateType() CertificateType {
	if o == nil || isNil(o.CertificateType) {
		var ret CertificateType
		return ret
	}
	return *o.CertificateType
}

// GetProduct returns the Product field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetProduct() string {
	if o == nil || isNil(o.Product) {
		var ret string
		return ret
	}
	return *o.Product
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SSLCertificatePayload) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetProperties() map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]string
		return ret
	}
	return o.Properties
}

// GetProviderID returns the ProviderID field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetProviderID() string {
	if o == nil || isNil(o.ProviderID) {
		var ret string
		return ret
	}
	return *o.ProviderID
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetStartDate() time.Time {
	if o == nil || isNil(o.StartDate) {
		var ret time.Time
		return ret
	}
	return *o.StartDate
}

// GetSubscriptionEndDate returns the SubscriptionEndDate field value if set, zero value otherwise.
func (o *SSLCertificatePayload) GetSubscriptionEndDate() time.Time {
	if o == nil || isNil(o.SubscriptionEndDate) {
		var ret time.Time
		return ret
	}
	return *o.SubscriptionEndDate
}

func (o SSLCertificatePayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLCertificatePayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.ValidationType) {
		toSerialize["validationType"] = o.ValidationType
	}
	if !isNil(o.CertificateType) {
		toSerialize["certificateType"] = o.CertificateType
	}
	if !isNil(o.Product) {
		toSerialize["product"] = o.Product
	}
	if !isNil(o.DomainName) {
		toSerialize["domainName"] = o.DomainName
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if o.AddressLine != nil {
		toSerialize["addressLine"] = o.AddressLine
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
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	if !isNil(o.ProviderID) {
		toSerialize["providerId"] = o.ProviderID
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.StartDate) {
		toSerialize["startDate"] = o.StartDate
	}
	if !isNil(o.SubscriptionEndDate) {
		toSerialize["subscriptionEndDate"] = o.SubscriptionEndDate
	}
	return toSerialize, nil
}
