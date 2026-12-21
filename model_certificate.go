// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Certificate An SSL certificate
type Certificate struct {
	// The certificate ID
	ID int64 `json:"id"`
	// The SSL provider that issued the certificate
	Provider *SSLProvider `json:"provider,omitempty"`
	// The handle of the contact for the certificate
	Contact *string `json:"contact,omitempty"`
	// The customer the certificate belongs to
	Customer *string `json:"customer,omitempty"`
	// The validation type of the certificate
	ValidationType SSLValidationType `json:"validationType"`
	// The type of certificate
	CertificateType CertificateType `json:"certificateType"`
	// The product the certificate was requested with
	Product string `json:"product"`
	// The Certificate Signing Request the certificate was issued for
	CSR *string `json:"csr,omitempty"`
	// The common name of the certificate
	DomainName string `json:"domainName"`
	// The organization
	Organization *string `json:"organization,omitempty"`
	// The department
	Department *string `json:"department,omitempty"`
	// The address lines
	AddressLine []string `json:"addressLine,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The postal code
	PostalCode *string `json:"postalCode,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// Chamber Of Commerce identifier
	Coc *string `json:"coc,omitempty"`
	// Provider specific certificate properties
	Properties map[string]string `json:"properties,omitempty"`
	// The ID of the certificate at the provider
	ProviderID *string `json:"providerId,omitempty"`
	// The ID of the process the certificate was requested with, absent for certificates from before 2020
	Process *int64 `json:"process,omitempty"`
	// The date the certificate expires
	ExpiryDate time.Time `json:"expiryDate"`
	// The date the certificate becomes valid
	StartDate time.Time `json:"startDate"`
	// The date the subscription for the certificate ends
	SubscriptionEndDate *time.Time `json:"subscriptionEndDate,omitempty"`
	// The subject alternative names of the certificate
	SAN []string `json:"san,omitempty"`
	// The status of the certificate
	Status CertificateStatus `json:"status"`
	// The public key algorithm of the certificate
	PublicKeyAlgorithm *PublicKeyAlgorithm `json:"publicKeyAlgorithm,omitempty"`
	// The public key size of the certificate, in bits
	PublicKeySize *int32 `json:"publicKeySize,omitempty"`
	// The issued certificate, PEM encoded
	Certificate *string `json:"certificate,omitempty"`
	// The fingerprint of the certificate
	Fingerprint *string `json:"fingerprint,omitempty"`
}

type _Certificate Certificate

// NewCertificate returns a Certificate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCertificate(iD int64, validationType SSLValidationType, certificateType CertificateType, product string, domainName string, expiryDate time.Time, startDate time.Time, status CertificateStatus) *Certificate {
	this := Certificate{}
	this.ID = iD
	this.ValidationType = validationType
	this.CertificateType = certificateType
	this.Product = product
	this.DomainName = domainName
	this.ExpiryDate = expiryDate
	this.StartDate = startDate
	this.Status = status
	return &this
}

// GetID returns the ID field value
func (o *Certificate) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *Certificate) GetProvider() SSLProvider {
	if o == nil || isNil(o.Provider) {
		var ret SSLProvider
		return ret
	}
	return *o.Provider
}

// GetContact returns the Contact field value if set, zero value otherwise.
func (o *Certificate) GetContact() string {
	if o == nil || isNil(o.Contact) {
		var ret string
		return ret
	}
	return *o.Contact
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *Certificate) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetValidationType returns the ValidationType field value
func (o *Certificate) GetValidationType() SSLValidationType {
	if o == nil {
		var ret SSLValidationType
		return ret
	}

	return o.ValidationType
}

// GetCertificateType returns the CertificateType field value
func (o *Certificate) GetCertificateType() CertificateType {
	if o == nil {
		var ret CertificateType
		return ret
	}

	return o.CertificateType
}

// GetProduct returns the Product field value
func (o *Certificate) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetCSR returns the CSR field value if set, zero value otherwise.
func (o *Certificate) GetCSR() string {
	if o == nil || isNil(o.CSR) {
		var ret string
		return ret
	}
	return *o.CSR
}

// GetDomainName returns the DomainName field value
func (o *Certificate) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *Certificate) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetDepartment returns the Department field value if set, zero value otherwise.
func (o *Certificate) GetDepartment() string {
	if o == nil || isNil(o.Department) {
		var ret string
		return ret
	}
	return *o.Department
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *Certificate) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *Certificate) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *Certificate) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *Certificate) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *Certificate) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *Certificate) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *Certificate) GetProperties() map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]string
		return ret
	}
	return o.Properties
}

// GetProviderID returns the ProviderID field value if set, zero value otherwise.
func (o *Certificate) GetProviderID() string {
	if o == nil || isNil(o.ProviderID) {
		var ret string
		return ret
	}
	return *o.ProviderID
}

// GetProcess returns the Process field value if set, zero value otherwise.
func (o *Certificate) GetProcess() int64 {
	if o == nil || isNil(o.Process) {
		var ret int64
		return ret
	}
	return *o.Process
}

// GetExpiryDate returns the ExpiryDate field value
func (o *Certificate) GetExpiryDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.ExpiryDate
}

// GetStartDate returns the StartDate field value
func (o *Certificate) GetStartDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.StartDate
}

// GetSubscriptionEndDate returns the SubscriptionEndDate field value if set, zero value otherwise.
func (o *Certificate) GetSubscriptionEndDate() time.Time {
	if o == nil || isNil(o.SubscriptionEndDate) {
		var ret time.Time
		return ret
	}
	return *o.SubscriptionEndDate
}

// GetSAN returns the SAN field value if set, zero value otherwise.
func (o *Certificate) GetSAN() []string {
	if o == nil || isNil(o.SAN) {
		var ret []string
		return ret
	}
	return o.SAN
}

// GetStatus returns the Status field value
func (o *Certificate) GetStatus() CertificateStatus {
	if o == nil {
		var ret CertificateStatus
		return ret
	}

	return o.Status
}

// GetPublicKeyAlgorithm returns the PublicKeyAlgorithm field value if set, zero value otherwise.
func (o *Certificate) GetPublicKeyAlgorithm() PublicKeyAlgorithm {
	if o == nil || isNil(o.PublicKeyAlgorithm) {
		var ret PublicKeyAlgorithm
		return ret
	}
	return *o.PublicKeyAlgorithm
}

// GetPublicKeySize returns the PublicKeySize field value if set, zero value otherwise.
func (o *Certificate) GetPublicKeySize() int32 {
	if o == nil || isNil(o.PublicKeySize) {
		var ret int32
		return ret
	}
	return *o.PublicKeySize
}

// GetCertificate returns the Certificate field value if set, zero value otherwise.
func (o *Certificate) GetCertificate() string {
	if o == nil || isNil(o.Certificate) {
		var ret string
		return ret
	}
	return *o.Certificate
}

// GetFingerprint returns the Fingerprint field value if set, zero value otherwise.
func (o *Certificate) GetFingerprint() string {
	if o == nil || isNil(o.Fingerprint) {
		var ret string
		return ret
	}
	return *o.Fingerprint
}

func (o Certificate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Certificate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	if !isNil(o.Contact) {
		toSerialize["contact"] = o.Contact
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	toSerialize["validationType"] = o.ValidationType
	toSerialize["certificateType"] = o.CertificateType
	toSerialize["product"] = o.Product
	if !isNil(o.CSR) {
		toSerialize["csr"] = o.CSR
	}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Department) {
		toSerialize["department"] = o.Department
	}
	if !isNil(o.AddressLine) {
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
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	if !isNil(o.ProviderID) {
		toSerialize["providerId"] = o.ProviderID
	}
	if !isNil(o.Process) {
		toSerialize["process"] = o.Process
	}
	toSerialize["expiryDate"] = o.ExpiryDate
	toSerialize["startDate"] = o.StartDate
	if !isNil(o.SubscriptionEndDate) {
		toSerialize["subscriptionEndDate"] = o.SubscriptionEndDate
	}
	if !isNil(o.SAN) {
		toSerialize["san"] = o.SAN
	}
	toSerialize["status"] = o.Status
	if !isNil(o.PublicKeyAlgorithm) {
		toSerialize["publicKeyAlgorithm"] = o.PublicKeyAlgorithm
	}
	if !isNil(o.PublicKeySize) {
		toSerialize["publicKeySize"] = o.PublicKeySize
	}
	if !isNil(o.Certificate) {
		toSerialize["certificate"] = o.Certificate
	}
	if !isNil(o.Fingerprint) {
		toSerialize["fingerprint"] = o.Fingerprint
	}
	return toSerialize, nil
}

func (o *Certificate) UnmarshalJSON(data []byte) (err error) {
	varCertificate := _Certificate{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCertificate)

	if err != nil {
		return err
	}

	*o = Certificate(varCertificate)

	return err
}
