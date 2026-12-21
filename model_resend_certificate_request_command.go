// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ResendCertificateRequestCommand Command to resend the domain control validation of a certificate request process.
type ResendCertificateRequestCommand struct {
	// The domain control validation to use, one entry per common name to resend the validation for
	DCV []CertificateDCV `json:"dcv"`
}

type _ResendCertificateRequestCommand ResendCertificateRequestCommand

// NewResendCertificateRequestCommand returns a ResendCertificateRequestCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewResendCertificateRequestCommand(dcv []CertificateDCV) *ResendCertificateRequestCommand {
	this := ResendCertificateRequestCommand{}
	this.DCV = dcv
	return &this
}

// GetDCV returns the DCV field value
func (o *ResendCertificateRequestCommand) GetDCV() []CertificateDCV {
	if o == nil {
		var ret []CertificateDCV
		return ret
	}

	return o.DCV
}

// SetDCV sets field value
func (o *ResendCertificateRequestCommand) SetDCV(v []CertificateDCV) {
	o.DCV = v
}

func (o ResendCertificateRequestCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ResendCertificateRequestCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["dcv"] = o.DCV
	return toSerialize, nil
}

func (o *ResendCertificateRequestCommand) UnmarshalJSON(data []byte) (err error) {
	varResendCertificateRequestCommand := _ResendCertificateRequestCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varResendCertificateRequestCommand)

	if err != nil {
		return err
	}

	*o = ResendCertificateRequestCommand(varResendCertificateRequestCommand)

	return err
}
