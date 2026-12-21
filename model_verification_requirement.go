// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// VerificationRequirement A requirement the verification of the registrant has to meet
type VerificationRequirement struct {
	// The claims of which any must be present in the verification
	Claims []ContactVerificationClaim `json:"claims,omitempty"`
	// The allowed verification methods, any method is allowed if absent
	Methods []ContactVerificationMethod `json:"methods,omitempty"`
	// The allowed proofs, any proof is allowed if absent
	Proofs []ContactVerificationProof `json:"proofs,omitempty"`
	// The maximum age of the verification, as an ISO-8601 period
	MaxAge *string `json:"maxAge,omitempty"`
}

// NewVerificationRequirement returns a VerificationRequirement with the properties the api requires, and no
// other: a property left unset is not sent.
func NewVerificationRequirement() *VerificationRequirement {
	this := VerificationRequirement{}
	return &this
}

// GetClaims returns the Claims field value if set, zero value otherwise.
func (o *VerificationRequirement) GetClaims() []ContactVerificationClaim {
	if o == nil || isNil(o.Claims) {
		var ret []ContactVerificationClaim
		return ret
	}
	return o.Claims
}

// GetMethods returns the Methods field value if set, zero value otherwise.
func (o *VerificationRequirement) GetMethods() []ContactVerificationMethod {
	if o == nil || isNil(o.Methods) {
		var ret []ContactVerificationMethod
		return ret
	}
	return o.Methods
}

// GetProofs returns the Proofs field value if set, zero value otherwise.
func (o *VerificationRequirement) GetProofs() []ContactVerificationProof {
	if o == nil || isNil(o.Proofs) {
		var ret []ContactVerificationProof
		return ret
	}
	return o.Proofs
}

// GetMaxAge returns the MaxAge field value if set, zero value otherwise.
func (o *VerificationRequirement) GetMaxAge() string {
	if o == nil || isNil(o.MaxAge) {
		var ret string
		return ret
	}
	return *o.MaxAge
}

func (o VerificationRequirement) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o VerificationRequirement) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Claims) {
		toSerialize["claims"] = o.Claims
	}
	if !isNil(o.Methods) {
		toSerialize["methods"] = o.Methods
	}
	if !isNil(o.Proofs) {
		toSerialize["proofs"] = o.Proofs
	}
	if !isNil(o.MaxAge) {
		toSerialize["maxAge"] = o.MaxAge
	}
	return toSerialize, nil
}
