// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ContactVerificationCommand A verification performed for the contact
type ContactVerificationCommand struct {
	// The date the contact has been verified
	VerificationDate time.Time `json:"verificationDate"`
	// The verification method
	Method ContactVerificationMethod `json:"method"`
	// The verification proof
	Proof ContactVerificationProof `json:"proof"`
	// The ID of the verification you have on file
	ExternalID string `json:"externalId"`
	// Set of claims that are made with this verification
	Claims []ContactVerificationClaim `json:"claims"`
}

type _ContactVerificationCommand ContactVerificationCommand

// NewContactVerificationCommand returns a ContactVerificationCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactVerificationCommand(verificationDate time.Time, method ContactVerificationMethod, proof ContactVerificationProof, externalID string, claims []ContactVerificationClaim) *ContactVerificationCommand {
	this := ContactVerificationCommand{}
	this.VerificationDate = verificationDate
	this.Method = method
	this.Proof = proof
	this.ExternalID = externalID
	this.Claims = claims
	return &this
}

// GetVerificationDate returns the VerificationDate field value
func (o *ContactVerificationCommand) GetVerificationDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.VerificationDate
}

// SetVerificationDate sets field value
func (o *ContactVerificationCommand) SetVerificationDate(v time.Time) {
	o.VerificationDate = v
}

// GetMethod returns the Method field value
func (o *ContactVerificationCommand) GetMethod() ContactVerificationMethod {
	if o == nil {
		var ret ContactVerificationMethod
		return ret
	}

	return o.Method
}

// SetMethod sets field value
func (o *ContactVerificationCommand) SetMethod(v ContactVerificationMethod) {
	o.Method = v
}

// GetProof returns the Proof field value
func (o *ContactVerificationCommand) GetProof() ContactVerificationProof {
	if o == nil {
		var ret ContactVerificationProof
		return ret
	}

	return o.Proof
}

// SetProof sets field value
func (o *ContactVerificationCommand) SetProof(v ContactVerificationProof) {
	o.Proof = v
}

// GetExternalID returns the ExternalID field value
func (o *ContactVerificationCommand) GetExternalID() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ExternalID
}

// SetExternalID sets field value
func (o *ContactVerificationCommand) SetExternalID(v string) {
	o.ExternalID = v
}

// GetClaims returns the Claims field value
func (o *ContactVerificationCommand) GetClaims() []ContactVerificationClaim {
	if o == nil {
		var ret []ContactVerificationClaim
		return ret
	}

	return o.Claims
}

// SetClaims sets field value
func (o *ContactVerificationCommand) SetClaims(v []ContactVerificationClaim) {
	o.Claims = v
}

func (o ContactVerificationCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactVerificationCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["verificationDate"] = o.VerificationDate
	toSerialize["method"] = o.Method
	toSerialize["proof"] = o.Proof
	toSerialize["externalId"] = o.ExternalID
	toSerialize["claims"] = o.Claims
	return toSerialize, nil
}

func (o *ContactVerificationCommand) UnmarshalJSON(data []byte) (err error) {
	varContactVerificationCommand := _ContactVerificationCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactVerificationCommand)

	if err != nil {
		return err
	}

	*o = ContactVerificationCommand(varContactVerificationCommand)

	return err
}
