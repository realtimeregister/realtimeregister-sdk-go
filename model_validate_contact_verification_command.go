// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ValidateContactVerificationCommand A verification to request for the contact
type ValidateContactVerificationCommand struct {
	// The claim to verify
	Claim ContactVerificationClaim `json:"claim"`
}

type _ValidateContactVerificationCommand ValidateContactVerificationCommand

// NewValidateContactVerificationCommand returns a ValidateContactVerificationCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidateContactVerificationCommand(claim ContactVerificationClaim) *ValidateContactVerificationCommand {
	this := ValidateContactVerificationCommand{}
	this.Claim = claim
	return &this
}

// GetClaim returns the Claim field value
func (o *ValidateContactVerificationCommand) GetClaim() ContactVerificationClaim {
	if o == nil {
		var ret ContactVerificationClaim
		return ret
	}

	return o.Claim
}

// SetClaim sets field value
func (o *ValidateContactVerificationCommand) SetClaim(v ContactVerificationClaim) {
	o.Claim = v
}

func (o ValidateContactVerificationCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidateContactVerificationCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["claim"] = o.Claim
	return toSerialize, nil
}

func (o *ValidateContactVerificationCommand) UnmarshalJSON(data []byte) (err error) {
	varValidateContactVerificationCommand := _ValidateContactVerificationCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varValidateContactVerificationCommand)

	if err != nil {
		return err
	}

	*o = ValidateContactVerificationCommand(varValidateContactVerificationCommand)

	return err
}
