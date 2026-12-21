// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SSLValidationResponse is a model of the api.
type SSLValidationResponse struct {
	Organization *ValidationStatus          `json:"organization,omitempty"`
	Docs         *ValidationStatus          `json:"docs,omitempty"`
	Voice        *ValidationStatus          `json:"voice,omitempty"`
	Whois        *ValidationStatus          `json:"whois,omitempty"`
	Agreement    *ValidationStatus          `json:"agreement,omitempty"`
	DCV          []SSLDCVValidationResponse `json:"dcv,omitempty"`
}

// NewSSLValidationResponse returns a SSLValidationResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLValidationResponse() *SSLValidationResponse {
	this := SSLValidationResponse{}
	return &this
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetOrganization() ValidationStatus {
	if o == nil || isNil(o.Organization) {
		var ret ValidationStatus
		return ret
	}
	return *o.Organization
}

// GetDocs returns the Docs field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetDocs() ValidationStatus {
	if o == nil || isNil(o.Docs) {
		var ret ValidationStatus
		return ret
	}
	return *o.Docs
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetVoice() ValidationStatus {
	if o == nil || isNil(o.Voice) {
		var ret ValidationStatus
		return ret
	}
	return *o.Voice
}

// GetWhois returns the Whois field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetWhois() ValidationStatus {
	if o == nil || isNil(o.Whois) {
		var ret ValidationStatus
		return ret
	}
	return *o.Whois
}

// GetAgreement returns the Agreement field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetAgreement() ValidationStatus {
	if o == nil || isNil(o.Agreement) {
		var ret ValidationStatus
		return ret
	}
	return *o.Agreement
}

// GetDCV returns the DCV field value if set, zero value otherwise.
func (o *SSLValidationResponse) GetDCV() []SSLDCVValidationResponse {
	if o == nil || isNil(o.DCV) {
		var ret []SSLDCVValidationResponse
		return ret
	}
	return o.DCV
}

func (o SSLValidationResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLValidationResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Docs) {
		toSerialize["docs"] = o.Docs
	}
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Whois) {
		toSerialize["whois"] = o.Whois
	}
	if !isNil(o.Agreement) {
		toSerialize["agreement"] = o.Agreement
	}
	if !isNil(o.DCV) {
		toSerialize["dcv"] = o.DCV
	}
	return toSerialize, nil
}
