// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SSLProduct An SSL product
type SSLProduct struct {
	// SSL product identifier
	Product string `json:"product"`
	// SSL supplier brand
	Brand string `json:"brand"`
	// Product name
	Name string `json:"name"`
	// The type of validation
	ValidationType SSLValidationType `json:"validationType"`
	// The type of certificate
	CertificateType CertificateType `json:"certificateType"`
	// The maximum amount of insurance in US dollars that will be paid to end users when a certificate is issued in error
	Warranty int64 `json:"warranty"`
	// An indication of the time required for issuing a certificate during business hours
	IssueTime string `json:"issueTime"`
	// Number of included domains (multi domain only)
	IncludedDomains *int64 `json:"includedDomains,omitempty"`
	// Maximum number of domains (multi domain only)
	MaxDomains *int64 `json:"maxDomains,omitempty"`
	// The amount of days before the certificate can be renewed
	RenewalWindow int32 `json:"renewalWindow"`
	// Features available
	Features []SSLProductFeature `json:"features,omitempty"`
	// Certificate request fields that are required for this product
	RequiredFields []SSLProductField `json:"requiredFields,omitempty"`
	// Certificate request fields that can optionally be specified for this product
	OptionalFields []SSLProductField `json:"optionalFields,omitempty"`
	// Periods available, in months
	Periods []int32 `json:"periods"`
	// List of product identifiers that can renew to this product
	RenewFrom []string `json:"renewFrom,omitempty"`
}

type _SslProduct SSLProduct

// NewSSLProduct returns a SSLProduct with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLProduct(product string, brand string, name string, validationType SSLValidationType, certificateType CertificateType, warranty int64, issueTime string, renewalWindow int32, periods []int32) *SSLProduct {
	this := SSLProduct{}
	this.Product = product
	this.Brand = brand
	this.Name = name
	this.ValidationType = validationType
	this.CertificateType = certificateType
	this.Warranty = warranty
	this.IssueTime = issueTime
	this.RenewalWindow = renewalWindow
	this.Periods = periods
	return &this
}

// GetProduct returns the Product field value
func (o *SSLProduct) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetBrand returns the Brand field value
func (o *SSLProduct) GetBrand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Brand
}

// GetName returns the Name field value
func (o *SSLProduct) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetValidationType returns the ValidationType field value
func (o *SSLProduct) GetValidationType() SSLValidationType {
	if o == nil {
		var ret SSLValidationType
		return ret
	}

	return o.ValidationType
}

// GetCertificateType returns the CertificateType field value
func (o *SSLProduct) GetCertificateType() CertificateType {
	if o == nil {
		var ret CertificateType
		return ret
	}

	return o.CertificateType
}

// GetWarranty returns the Warranty field value
func (o *SSLProduct) GetWarranty() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Warranty
}

// GetIssueTime returns the IssueTime field value
func (o *SSLProduct) GetIssueTime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.IssueTime
}

// GetIncludedDomains returns the IncludedDomains field value if set, zero value otherwise.
func (o *SSLProduct) GetIncludedDomains() int64 {
	if o == nil || isNil(o.IncludedDomains) {
		var ret int64
		return ret
	}
	return *o.IncludedDomains
}

// GetMaxDomains returns the MaxDomains field value if set, zero value otherwise.
func (o *SSLProduct) GetMaxDomains() int64 {
	if o == nil || isNil(o.MaxDomains) {
		var ret int64
		return ret
	}
	return *o.MaxDomains
}

// GetRenewalWindow returns the RenewalWindow field value
func (o *SSLProduct) GetRenewalWindow() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.RenewalWindow
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *SSLProduct) GetFeatures() []SSLProductFeature {
	if o == nil || isNil(o.Features) {
		var ret []SSLProductFeature
		return ret
	}
	return o.Features
}

// GetRequiredFields returns the RequiredFields field value if set, zero value otherwise.
func (o *SSLProduct) GetRequiredFields() []SSLProductField {
	if o == nil || isNil(o.RequiredFields) {
		var ret []SSLProductField
		return ret
	}
	return o.RequiredFields
}

// GetOptionalFields returns the OptionalFields field value if set, zero value otherwise.
func (o *SSLProduct) GetOptionalFields() []SSLProductField {
	if o == nil || isNil(o.OptionalFields) {
		var ret []SSLProductField
		return ret
	}
	return o.OptionalFields
}

// GetPeriods returns the Periods field value
func (o *SSLProduct) GetPeriods() []int32 {
	if o == nil {
		var ret []int32
		return ret
	}

	return o.Periods
}

// GetRenewFrom returns the RenewFrom field value if set, zero value otherwise.
func (o *SSLProduct) GetRenewFrom() []string {
	if o == nil || isNil(o.RenewFrom) {
		var ret []string
		return ret
	}
	return o.RenewFrom
}

func (o SSLProduct) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLProduct) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["product"] = o.Product
	toSerialize["brand"] = o.Brand
	toSerialize["name"] = o.Name
	toSerialize["validationType"] = o.ValidationType
	toSerialize["certificateType"] = o.CertificateType
	toSerialize["warranty"] = o.Warranty
	toSerialize["issueTime"] = o.IssueTime
	if !isNil(o.IncludedDomains) {
		toSerialize["includedDomains"] = o.IncludedDomains
	}
	if !isNil(o.MaxDomains) {
		toSerialize["maxDomains"] = o.MaxDomains
	}
	toSerialize["renewalWindow"] = o.RenewalWindow
	if !isNil(o.Features) {
		toSerialize["features"] = o.Features
	}
	if !isNil(o.RequiredFields) {
		toSerialize["requiredFields"] = o.RequiredFields
	}
	if !isNil(o.OptionalFields) {
		toSerialize["optionalFields"] = o.OptionalFields
	}
	toSerialize["periods"] = o.Periods
	if !isNil(o.RenewFrom) {
		toSerialize["renewFrom"] = o.RenewFrom
	}
	return toSerialize, nil
}

func (o *SSLProduct) UnmarshalJSON(data []byte) (err error) {
	varSslProduct := _SslProduct{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSslProduct)

	if err != nil {
		return err
	}

	*o = SSLProduct(varSslProduct)

	return err
}
