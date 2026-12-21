// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// CSRInfoResponse The decoded contents of a Certificate Signing Request.
type CSRInfoResponse struct {
	Subject            *string `json:"subject,omitempty"`
	Country            *string `json:"country,omitempty"`
	State              *string `json:"state,omitempty"`
	Locality           *string `json:"locality,omitempty"`
	Organization       *string `json:"organization,omitempty"`
	OrganizationalUnit *string `json:"organizationalUnit,omitempty"`
	CommonName         *string `json:"commonName,omitempty"`
	// The public key size, in bits
	PublicKeySize      *int32              `json:"publicKeySize,omitempty"`
	PublicKeyAlgorithm *PublicKeyAlgorithm `json:"publicKeyAlgorithm,omitempty"`
	Street             []string            `json:"street,omitempty"`
	PostalCode         *string             `json:"postalCode,omitempty"`
	EmailAddress       *string             `json:"emailAddress,omitempty"`
	AltNames           []string            `json:"altNames,omitempty"`
	Md5                *string             `json:"md5,omitempty"`
	Sha256             *string             `json:"sha256,omitempty"`
}

// NewCSRInfoResponse returns a CSRInfoResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCSRInfoResponse() *CSRInfoResponse {
	this := CSRInfoResponse{}
	return &this
}

// GetSubject returns the Subject field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetSubject() string {
	if o == nil || isNil(o.Subject) {
		var ret string
		return ret
	}
	return *o.Subject
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetState returns the State field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetLocality returns the Locality field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetLocality() string {
	if o == nil || isNil(o.Locality) {
		var ret string
		return ret
	}
	return *o.Locality
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetOrganizationalUnit returns the OrganizationalUnit field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetOrganizationalUnit() string {
	if o == nil || isNil(o.OrganizationalUnit) {
		var ret string
		return ret
	}
	return *o.OrganizationalUnit
}

// GetCommonName returns the CommonName field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetCommonName() string {
	if o == nil || isNil(o.CommonName) {
		var ret string
		return ret
	}
	return *o.CommonName
}

// GetPublicKeySize returns the PublicKeySize field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetPublicKeySize() int32 {
	if o == nil || isNil(o.PublicKeySize) {
		var ret int32
		return ret
	}
	return *o.PublicKeySize
}

// GetPublicKeyAlgorithm returns the PublicKeyAlgorithm field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetPublicKeyAlgorithm() PublicKeyAlgorithm {
	if o == nil || isNil(o.PublicKeyAlgorithm) {
		var ret PublicKeyAlgorithm
		return ret
	}
	return *o.PublicKeyAlgorithm
}

// GetStreet returns the Street field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetStreet() []string {
	if o == nil || isNil(o.Street) {
		var ret []string
		return ret
	}
	return o.Street
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetEmailAddress returns the EmailAddress field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetEmailAddress() string {
	if o == nil || isNil(o.EmailAddress) {
		var ret string
		return ret
	}
	return *o.EmailAddress
}

// GetAltNames returns the AltNames field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetAltNames() []string {
	if o == nil || isNil(o.AltNames) {
		var ret []string
		return ret
	}
	return o.AltNames
}

// GetMd5 returns the Md5 field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetMd5() string {
	if o == nil || isNil(o.Md5) {
		var ret string
		return ret
	}
	return *o.Md5
}

// GetSha256 returns the Sha256 field value if set, zero value otherwise.
func (o *CSRInfoResponse) GetSha256() string {
	if o == nil || isNil(o.Sha256) {
		var ret string
		return ret
	}
	return *o.Sha256
}

func (o CSRInfoResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CSRInfoResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Subject) {
		toSerialize["subject"] = o.Subject
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Locality) {
		toSerialize["locality"] = o.Locality
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.OrganizationalUnit) {
		toSerialize["organizationalUnit"] = o.OrganizationalUnit
	}
	if !isNil(o.CommonName) {
		toSerialize["commonName"] = o.CommonName
	}
	if !isNil(o.PublicKeySize) {
		toSerialize["publicKeySize"] = o.PublicKeySize
	}
	if !isNil(o.PublicKeyAlgorithm) {
		toSerialize["publicKeyAlgorithm"] = o.PublicKeyAlgorithm
	}
	if !isNil(o.Street) {
		toSerialize["street"] = o.Street
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.EmailAddress) {
		toSerialize["emailAddress"] = o.EmailAddress
	}
	if !isNil(o.AltNames) {
		toSerialize["altNames"] = o.AltNames
	}
	if !isNil(o.Md5) {
		toSerialize["md5"] = o.Md5
	}
	if !isNil(o.Sha256) {
		toSerialize["sha256"] = o.Sha256
	}
	return toSerialize, nil
}
