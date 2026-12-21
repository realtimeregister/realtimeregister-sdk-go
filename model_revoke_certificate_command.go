// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// RevokeCertificateCommand Command to revoke a certificate.
type RevokeCertificateCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The reason the certificate is being revoked
	Reason *string `json:"reason,omitempty"`
}

// NewRevokeCertificateCommand returns a RevokeCertificateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRevokeCertificateCommand() *RevokeCertificateCommand {
	this := RevokeCertificateCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *RevokeCertificateCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *RevokeCertificateCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *RevokeCertificateCommand) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

// SetReason sets the Reason field.
func (o *RevokeCertificateCommand) SetReason(v string) {
	o.Reason = &v
}

func (o RevokeCertificateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RevokeCertificateCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Reason) {
		toSerialize["reason"] = o.Reason
	}
	return toSerialize, nil
}
