// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CertificateApprover The approver
type CertificateApprover struct {
	// First name of the approver
	FirstName string `json:"firstName"`
	// Last name of the approver
	LastName string `json:"lastName"`
	// Job title of the approver
	JobTitle *string `json:"jobTitle,omitempty"`
	// Email address of the approver
	Email string `json:"email"`
	// The voice telephone number of the approver
	Voice string `json:"voice"`
}

type _CertificateApprover CertificateApprover

// NewCertificateApprover returns a CertificateApprover with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCertificateApprover(firstName string, lastName string, email string, voice string) *CertificateApprover {
	this := CertificateApprover{}
	this.FirstName = firstName
	this.LastName = lastName
	this.Email = email
	this.Voice = voice
	return &this
}

// GetFirstName returns the FirstName field value
func (o *CertificateApprover) GetFirstName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.FirstName
}

// SetFirstName sets field value
func (o *CertificateApprover) SetFirstName(v string) {
	o.FirstName = v
}

// GetLastName returns the LastName field value
func (o *CertificateApprover) GetLastName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LastName
}

// SetLastName sets field value
func (o *CertificateApprover) SetLastName(v string) {
	o.LastName = v
}

// GetJobTitle returns the JobTitle field value if set, zero value otherwise.
func (o *CertificateApprover) GetJobTitle() string {
	if o == nil || isNil(o.JobTitle) {
		var ret string
		return ret
	}
	return *o.JobTitle
}

// SetJobTitle sets the JobTitle field.
func (o *CertificateApprover) SetJobTitle(v string) {
	o.JobTitle = &v
}

// GetEmail returns the Email field value
func (o *CertificateApprover) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// SetEmail sets field value
func (o *CertificateApprover) SetEmail(v string) {
	o.Email = v
}

// GetVoice returns the Voice field value
func (o *CertificateApprover) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// SetVoice sets field value
func (o *CertificateApprover) SetVoice(v string) {
	o.Voice = v
}

func (o CertificateApprover) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CertificateApprover) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["firstName"] = o.FirstName
	toSerialize["lastName"] = o.LastName
	if !isNil(o.JobTitle) {
		toSerialize["jobTitle"] = o.JobTitle
	}
	toSerialize["email"] = o.Email
	toSerialize["voice"] = o.Voice
	return toSerialize, nil
}

func (o *CertificateApprover) UnmarshalJSON(data []byte) (err error) {
	varCertificateApprover := _CertificateApprover{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCertificateApprover)

	if err != nil {
		return err
	}

	*o = CertificateApprover(varCertificateApprover)

	return err
}
