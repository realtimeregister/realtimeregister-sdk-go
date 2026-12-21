// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CertificateDCV A Domain Control Validation entry
type CertificateDCV struct {
	// The common name for this DCV entry
	CommonName string `json:"commonName"`
	// The validation type used for this DCV entry
	Type DCVType `json:"type"`
	// The email address for this DCV entry, required if "type" is set to "EMAIL"
	Email *string `json:"email,omitempty"`
}

type _CertificateDcv CertificateDCV

// NewCertificateDCV returns a CertificateDCV with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCertificateDCV(commonName string, type_ DCVType) *CertificateDCV {
	this := CertificateDCV{}
	this.CommonName = commonName
	this.Type = type_
	return &this
}

// GetCommonName returns the CommonName field value
func (o *CertificateDCV) GetCommonName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CommonName
}

// SetCommonName sets field value
func (o *CertificateDCV) SetCommonName(v string) {
	o.CommonName = v
}

// GetType returns the Type field value
func (o *CertificateDCV) GetType() DCVType {
	if o == nil {
		var ret DCVType
		return ret
	}

	return o.Type
}

// SetType sets field value
func (o *CertificateDCV) SetType(v DCVType) {
	o.Type = v
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *CertificateDCV) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// SetEmail sets the Email field.
func (o *CertificateDCV) SetEmail(v string) {
	o.Email = &v
}

func (o CertificateDCV) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CertificateDCV) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["commonName"] = o.CommonName
	toSerialize["type"] = o.Type
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	return toSerialize, nil
}

func (o *CertificateDCV) UnmarshalJSON(data []byte) (err error) {
	varCertificateDcv := _CertificateDcv{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCertificateDcv)

	if err != nil {
		return err
	}

	*o = CertificateDCV(varCertificateDcv)

	return err
}
