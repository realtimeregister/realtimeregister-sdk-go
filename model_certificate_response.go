// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// CertificateResponse A requested, renewed or reissued certificate.
type CertificateResponse struct {
	Validations       *SSLValidationResponse `json:"validations,omitempty"`
	RequiresAttention *bool                  `json:"requiresAttention,omitempty"`
	OneTimeLink       *string                `json:"oneTimeLink,omitempty"`
	CommonName        *string                `json:"commonName,omitempty"`
	ProviderID        *string                `json:"providerId,omitempty"`
	CertificateID     *int64                 `json:"certificateId,omitempty"`
}

// NewCertificateResponse returns a CertificateResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCertificateResponse() *CertificateResponse {
	this := CertificateResponse{}
	return &this
}

// GetValidations returns the Validations field value if set, zero value otherwise.
func (o *CertificateResponse) GetValidations() SSLValidationResponse {
	if o == nil || isNil(o.Validations) {
		var ret SSLValidationResponse
		return ret
	}
	return *o.Validations
}

// GetRequiresAttention returns the RequiresAttention field value if set, zero value otherwise.
func (o *CertificateResponse) GetRequiresAttention() bool {
	if o == nil || isNil(o.RequiresAttention) {
		var ret bool
		return ret
	}
	return *o.RequiresAttention
}

// GetOneTimeLink returns the OneTimeLink field value if set, zero value otherwise.
func (o *CertificateResponse) GetOneTimeLink() string {
	if o == nil || isNil(o.OneTimeLink) {
		var ret string
		return ret
	}
	return *o.OneTimeLink
}

// GetCommonName returns the CommonName field value if set, zero value otherwise.
func (o *CertificateResponse) GetCommonName() string {
	if o == nil || isNil(o.CommonName) {
		var ret string
		return ret
	}
	return *o.CommonName
}

// GetProviderID returns the ProviderID field value if set, zero value otherwise.
func (o *CertificateResponse) GetProviderID() string {
	if o == nil || isNil(o.ProviderID) {
		var ret string
		return ret
	}
	return *o.ProviderID
}

// GetCertificateID returns the CertificateID field value if set, zero value otherwise.
func (o *CertificateResponse) GetCertificateID() int64 {
	if o == nil || isNil(o.CertificateID) {
		var ret int64
		return ret
	}
	return *o.CertificateID
}

func (o CertificateResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CertificateResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Validations) {
		toSerialize["validations"] = o.Validations
	}
	if !isNil(o.RequiresAttention) {
		toSerialize["requiresAttention"] = o.RequiresAttention
	}
	if !isNil(o.OneTimeLink) {
		toSerialize["oneTimeLink"] = o.OneTimeLink
	}
	if !isNil(o.CommonName) {
		toSerialize["commonName"] = o.CommonName
	}
	if !isNil(o.ProviderID) {
		toSerialize["providerId"] = o.ProviderID
	}
	if !isNil(o.CertificateID) {
		toSerialize["certificateId"] = o.CertificateID
	}
	return toSerialize, nil
}
