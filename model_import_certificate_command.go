// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ImportCertificateCommand Command to import an existing certificate.
type ImportCertificateCommand struct {
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The certificate to import, PEM encoded
	Certificate string `json:"certificate"`
	// The Certificate Signing Request the certificate was issued for
	CSR *string `json:"csr,omitempty"`
	// Chamber Of Commerce identifier
	Coc *string `json:"coc,omitempty"`
	// The common name of the certificate. When omitted, the common name is taken from the certificate, or else from the subject alternative name with the fewest labels
	DomainName *string `json:"domainName,omitempty"`
}

type _ImportCertificateCommand ImportCertificateCommand

// NewImportCertificateCommand returns a ImportCertificateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewImportCertificateCommand(certificate string) *ImportCertificateCommand {
	this := ImportCertificateCommand{}
	this.Certificate = certificate
	return &this
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *ImportCertificateCommand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// SetCustomer sets the Customer field.
func (o *ImportCertificateCommand) SetCustomer(v string) {
	o.Customer = &v
}

// GetCertificate returns the Certificate field value
func (o *ImportCertificateCommand) GetCertificate() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Certificate
}

// SetCertificate sets field value
func (o *ImportCertificateCommand) SetCertificate(v string) {
	o.Certificate = v
}

// GetCSR returns the CSR field value if set, zero value otherwise.
func (o *ImportCertificateCommand) GetCSR() string {
	if o == nil || isNil(o.CSR) {
		var ret string
		return ret
	}
	return *o.CSR
}

// SetCSR sets the CSR field.
func (o *ImportCertificateCommand) SetCSR(v string) {
	o.CSR = &v
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *ImportCertificateCommand) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// SetCoc sets the Coc field.
func (o *ImportCertificateCommand) SetCoc(v string) {
	o.Coc = &v
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *ImportCertificateCommand) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// SetDomainName sets the DomainName field.
func (o *ImportCertificateCommand) SetDomainName(v string) {
	o.DomainName = &v
}

func (o ImportCertificateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ImportCertificateCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	toSerialize["certificate"] = o.Certificate
	if !isNil(o.CSR) {
		toSerialize["csr"] = o.CSR
	}
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	if !isNil(o.DomainName) {
		toSerialize["domainName"] = o.DomainName
	}
	return toSerialize, nil
}

func (o *ImportCertificateCommand) UnmarshalJSON(data []byte) (err error) {
	varImportCertificateCommand := _ImportCertificateCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varImportCertificateCommand)

	if err != nil {
		return err
	}

	*o = ImportCertificateCommand(varImportCertificateCommand)

	return err
}
