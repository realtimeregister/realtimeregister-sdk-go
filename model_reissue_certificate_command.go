// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ReissueCertificateCommand Command to reissue a certificate.
type ReissueCertificateCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// A valid Certificate Signing Request
	CSR string `json:"csr"`
	// Overrides the common name in the CSR, see requiredFields/optionalFields in the SSL product metadata for supported usage
	DomainName *string `json:"domainName,omitempty"`
	// List of DCVs for this certificate
	DCV []CertificateDCV `json:"dcv,omitempty"`
	// List of SAN domains, overrides the alternative names in the CSR, only applicable for multi domain certificates
	SAN []string `json:"san,omitempty"`
	// The organization, overrides the Organization field in the CSR
	Organization *string `json:"organization,omitempty"`
	// The state, taken from the CSR when not explicitly passed
	State *string `json:"state,omitempty"`
	// The address, see requiredFields/optionalFields in the SSL product metadata for supported usage
	Address *string `json:"address,omitempty"`
	// The postal code, see requiredFields/optionalFields in the SSL product metadata for supported usage
	PostalCode *string `json:"postalCode,omitempty"`
	// The city, overrides the City field in the CSR
	City *string `json:"city,omitempty"`
	// Chamber Of Commerce identifier, see requiredFields/optionalFields in the SSL product metadata for supported usage
	Coc *string `json:"coc,omitempty"`
	// Approver of the certificate, see requiredFields/optionalFields in the SSL product metadata for usage.
	Approver *CertificateApprover `json:"approver,omitempty"`
	// Preferred language for validations, if not supplied a default is selected based on the country. Supported languages may differ per provider.
	Language *CertificateRequestLanguage `json:"language,omitempty"`
	// An alphanumeric value of max 20 characters used for DCV validation, a random string is generated when not given
	UniqueValue *string `json:"uniqueValue,omitempty"`
	// Use auth key validation for direct issuance, see requiredFields/optionalFields in the SSL product metadata for supported usage
	AuthKey *bool `json:"authKey,omitempty"`
}

type _ReissueCertificateCommand ReissueCertificateCommand

// NewReissueCertificateCommand returns a ReissueCertificateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewReissueCertificateCommand(csr string) *ReissueCertificateCommand {
	this := ReissueCertificateCommand{}
	this.CSR = csr
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *ReissueCertificateCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetCSR returns the CSR field value
func (o *ReissueCertificateCommand) GetCSR() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CSR
}

// SetCSR sets field value
func (o *ReissueCertificateCommand) SetCSR(v string) {
	o.CSR = v
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// SetDomainName sets the DomainName field.
func (o *ReissueCertificateCommand) SetDomainName(v string) {
	o.DomainName = &v
}

// GetDCV returns the DCV field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetDCV() []CertificateDCV {
	if o == nil || isNil(o.DCV) {
		var ret []CertificateDCV
		return ret
	}
	return o.DCV
}

// SetDCV sets the DCV field.
func (o *ReissueCertificateCommand) SetDCV(v []CertificateDCV) {
	o.DCV = v
}

// GetSAN returns the SAN field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetSAN() []string {
	if o == nil || isNil(o.SAN) {
		var ret []string
		return ret
	}
	return o.SAN
}

// SetSAN sets the SAN field.
func (o *ReissueCertificateCommand) SetSAN(v []string) {
	o.SAN = v
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *ReissueCertificateCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *ReissueCertificateCommand) SetState(v string) {
	o.State = &v
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

// SetAddress sets the Address field.
func (o *ReissueCertificateCommand) SetAddress(v string) {
	o.Address = &v
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// SetPostalCode sets the PostalCode field.
func (o *ReissueCertificateCommand) SetPostalCode(v string) {
	o.PostalCode = &v
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// SetCity sets the City field.
func (o *ReissueCertificateCommand) SetCity(v string) {
	o.City = &v
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// SetCoc sets the Coc field.
func (o *ReissueCertificateCommand) SetCoc(v string) {
	o.Coc = &v
}

// GetApprover returns the Approver field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetApprover() CertificateApprover {
	if o == nil || isNil(o.Approver) {
		var ret CertificateApprover
		return ret
	}
	return *o.Approver
}

// SetApprover sets the Approver field.
func (o *ReissueCertificateCommand) SetApprover(v CertificateApprover) {
	o.Approver = &v
}

// GetLanguage returns the Language field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetLanguage() CertificateRequestLanguage {
	if o == nil || isNil(o.Language) {
		var ret CertificateRequestLanguage
		return ret
	}
	return *o.Language
}

// SetLanguage sets the Language field.
func (o *ReissueCertificateCommand) SetLanguage(v CertificateRequestLanguage) {
	o.Language = &v
}

// GetUniqueValue returns the UniqueValue field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetUniqueValue() string {
	if o == nil || isNil(o.UniqueValue) {
		var ret string
		return ret
	}
	return *o.UniqueValue
}

// SetUniqueValue sets the UniqueValue field.
func (o *ReissueCertificateCommand) SetUniqueValue(v string) {
	o.UniqueValue = &v
}

// GetAuthKey returns the AuthKey field value if set, zero value otherwise.
func (o *ReissueCertificateCommand) GetAuthKey() bool {
	if o == nil || isNil(o.AuthKey) {
		var ret bool
		return ret
	}
	return *o.AuthKey
}

// SetAuthKey sets the AuthKey field.
func (o *ReissueCertificateCommand) SetAuthKey(v bool) {
	o.AuthKey = &v
}

func (o ReissueCertificateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ReissueCertificateCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	toSerialize["csr"] = o.CSR
	if !isNil(o.DomainName) {
		toSerialize["domainName"] = o.DomainName
	}
	if !isNil(o.DCV) {
		toSerialize["dcv"] = o.DCV
	}
	if !isNil(o.SAN) {
		toSerialize["san"] = o.SAN
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Address) {
		toSerialize["address"] = o.Address
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	if !isNil(o.Approver) {
		toSerialize["approver"] = o.Approver
	}
	if !isNil(o.Language) {
		toSerialize["language"] = o.Language
	}
	if !isNil(o.UniqueValue) {
		toSerialize["uniqueValue"] = o.UniqueValue
	}
	if !isNil(o.AuthKey) {
		toSerialize["authKey"] = o.AuthKey
	}
	return toSerialize, nil
}

func (o *ReissueCertificateCommand) UnmarshalJSON(data []byte) (err error) {
	varReissueCertificateCommand := _ReissueCertificateCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varReissueCertificateCommand)

	if err != nil {
		return err
	}

	*o = ReissueCertificateCommand(varReissueCertificateCommand)

	return err
}
