// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ContactVerification A verification performed for the contact
type ContactVerification struct {
	// The date the verification was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the verification was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The date the verification was performed
	VerificationDate time.Time `json:"verificationDate"`
	// The source of the verification
	Source string `json:"source"`
	// The verification method
	Method ContactVerificationMethod `json:"method"`
	// The proof of the verification
	Proof ContactVerificationProof `json:"proof"`
	// The ID of the verification at the external provider
	ExternalID *string `json:"externalId,omitempty"`
	// The claims that were verified
	Claims []ContactVerificationClaim `json:"claims,omitempty"`
}

type _ContactVerification ContactVerification

// NewContactVerification returns a ContactVerification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactVerification(createdDate time.Time, verificationDate time.Time, source string, method ContactVerificationMethod, proof ContactVerificationProof) *ContactVerification {
	this := ContactVerification{}
	this.CreatedDate = createdDate
	this.VerificationDate = verificationDate
	this.Source = source
	this.Method = method
	this.Proof = proof
	return &this
}

// GetCreatedDate returns the CreatedDate field value
func (o *ContactVerification) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *ContactVerification) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetVerificationDate returns the VerificationDate field value
func (o *ContactVerification) GetVerificationDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.VerificationDate
}

// GetSource returns the Source field value
func (o *ContactVerification) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Source
}

// GetMethod returns the Method field value
func (o *ContactVerification) GetMethod() ContactVerificationMethod {
	if o == nil {
		var ret ContactVerificationMethod
		return ret
	}

	return o.Method
}

// GetProof returns the Proof field value
func (o *ContactVerification) GetProof() ContactVerificationProof {
	if o == nil {
		var ret ContactVerificationProof
		return ret
	}

	return o.Proof
}

// GetExternalID returns the ExternalID field value if set, zero value otherwise.
func (o *ContactVerification) GetExternalID() string {
	if o == nil || isNil(o.ExternalID) {
		var ret string
		return ret
	}
	return *o.ExternalID
}

// GetClaims returns the Claims field value if set, zero value otherwise.
func (o *ContactVerification) GetClaims() []ContactVerificationClaim {
	if o == nil || isNil(o.Claims) {
		var ret []ContactVerificationClaim
		return ret
	}
	return o.Claims
}

func (o ContactVerification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactVerification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["verificationDate"] = o.VerificationDate
	toSerialize["source"] = o.Source
	toSerialize["method"] = o.Method
	toSerialize["proof"] = o.Proof
	if !isNil(o.ExternalID) {
		toSerialize["externalId"] = o.ExternalID
	}
	if !isNil(o.Claims) {
		toSerialize["claims"] = o.Claims
	}
	return toSerialize, nil
}

func (o *ContactVerification) UnmarshalJSON(data []byte) (err error) {
	varContactVerification := _ContactVerification{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactVerification)

	if err != nil {
		return err
	}

	*o = ContactVerification(varContactVerification)

	return err
}
