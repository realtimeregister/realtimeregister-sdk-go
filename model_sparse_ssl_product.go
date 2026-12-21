// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseSSLProduct An SSL product
//
// The shape a `fields` selection answers with: SSLProduct with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SSLProduct and its guarantees back.
type SparseSSLProduct struct {
	// SSL product identifier
	Product *string `json:"product,omitempty"`
	// SSL supplier brand
	Brand *string `json:"brand,omitempty"`
	// Product name
	Name *string `json:"name,omitempty"`
	// The type of validation
	ValidationType *SSLValidationType `json:"validationType,omitempty"`
	// The type of certificate
	CertificateType *CertificateType `json:"certificateType,omitempty"`
	// The maximum amount of insurance in US dollars that will be paid to end users when a certificate is issued in error
	Warranty *int64 `json:"warranty,omitempty"`
	// An indication of the time required for issuing a certificate during business hours
	IssueTime *string `json:"issueTime,omitempty"`
	// Number of included domains (multi domain only)
	IncludedDomains *int64 `json:"includedDomains,omitempty"`
	// Maximum number of domains (multi domain only)
	MaxDomains *int64 `json:"maxDomains,omitempty"`
	// The amount of days before the certificate can be renewed
	RenewalWindow *int32 `json:"renewalWindow,omitempty"`
	// Features available
	Features []SSLProductFeature `json:"features,omitempty"`
	// Certificate request fields that are required for this product
	RequiredFields []SSLProductField `json:"requiredFields,omitempty"`
	// Certificate request fields that can optionally be specified for this product
	OptionalFields []SSLProductField `json:"optionalFields,omitempty"`
	// Periods available, in months
	Periods []int32 `json:"periods,omitempty"`
	// List of product identifiers that can renew to this product
	RenewFrom []string `json:"renewFrom,omitempty"`
}

// NewSparseSSLProduct returns a SparseSSLProduct with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSSLProduct() *SparseSSLProduct {
	this := SparseSSLProduct{}
	return &this
}

// GetProduct returns the Product field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetProduct() string {
	if o == nil || isNil(o.Product) {
		var ret string
		return ret
	}
	return *o.Product
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetValidationType returns the ValidationType field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetValidationType() SSLValidationType {
	if o == nil || isNil(o.ValidationType) {
		var ret SSLValidationType
		return ret
	}
	return *o.ValidationType
}

// GetCertificateType returns the CertificateType field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetCertificateType() CertificateType {
	if o == nil || isNil(o.CertificateType) {
		var ret CertificateType
		return ret
	}
	return *o.CertificateType
}

// GetWarranty returns the Warranty field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetWarranty() int64 {
	if o == nil || isNil(o.Warranty) {
		var ret int64
		return ret
	}
	return *o.Warranty
}

// GetIssueTime returns the IssueTime field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetIssueTime() string {
	if o == nil || isNil(o.IssueTime) {
		var ret string
		return ret
	}
	return *o.IssueTime
}

// GetIncludedDomains returns the IncludedDomains field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetIncludedDomains() int64 {
	if o == nil || isNil(o.IncludedDomains) {
		var ret int64
		return ret
	}
	return *o.IncludedDomains
}

// GetMaxDomains returns the MaxDomains field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetMaxDomains() int64 {
	if o == nil || isNil(o.MaxDomains) {
		var ret int64
		return ret
	}
	return *o.MaxDomains
}

// GetRenewalWindow returns the RenewalWindow field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetRenewalWindow() int32 {
	if o == nil || isNil(o.RenewalWindow) {
		var ret int32
		return ret
	}
	return *o.RenewalWindow
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetFeatures() []SSLProductFeature {
	if o == nil || isNil(o.Features) {
		var ret []SSLProductFeature
		return ret
	}
	return o.Features
}

// GetRequiredFields returns the RequiredFields field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetRequiredFields() []SSLProductField {
	if o == nil || isNil(o.RequiredFields) {
		var ret []SSLProductField
		return ret
	}
	return o.RequiredFields
}

// GetOptionalFields returns the OptionalFields field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetOptionalFields() []SSLProductField {
	if o == nil || isNil(o.OptionalFields) {
		var ret []SSLProductField
		return ret
	}
	return o.OptionalFields
}

// GetPeriods returns the Periods field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetPeriods() []int32 {
	if o == nil || isNil(o.Periods) {
		var ret []int32
		return ret
	}
	return o.Periods
}

// GetRenewFrom returns the RenewFrom field value if set, zero value otherwise.
func (o *SparseSSLProduct) GetRenewFrom() []string {
	if o == nil || isNil(o.RenewFrom) {
		var ret []string
		return ret
	}
	return o.RenewFrom
}

func (o SparseSSLProduct) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSSLProduct) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Product) {
		toSerialize["product"] = o.Product
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.ValidationType) {
		toSerialize["validationType"] = o.ValidationType
	}
	if !isNil(o.CertificateType) {
		toSerialize["certificateType"] = o.CertificateType
	}
	if !isNil(o.Warranty) {
		toSerialize["warranty"] = o.Warranty
	}
	if !isNil(o.IssueTime) {
		toSerialize["issueTime"] = o.IssueTime
	}
	if !isNil(o.IncludedDomains) {
		toSerialize["includedDomains"] = o.IncludedDomains
	}
	if !isNil(o.MaxDomains) {
		toSerialize["maxDomains"] = o.MaxDomains
	}
	if !isNil(o.RenewalWindow) {
		toSerialize["renewalWindow"] = o.RenewalWindow
	}
	if !isNil(o.Features) {
		toSerialize["features"] = o.Features
	}
	if !isNil(o.RequiredFields) {
		toSerialize["requiredFields"] = o.RequiredFields
	}
	if !isNil(o.OptionalFields) {
		toSerialize["optionalFields"] = o.OptionalFields
	}
	if !isNil(o.Periods) {
		toSerialize["periods"] = o.Periods
	}
	if !isNil(o.RenewFrom) {
		toSerialize["renewFrom"] = o.RenewFrom
	}
	return toSerialize, nil
}
