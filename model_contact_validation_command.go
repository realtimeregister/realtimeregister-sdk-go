// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ContactValidationCommand A validated category
type ContactValidationCommand struct {
	// The validated category
	Category string `json:"category"`
	// The version of the terms presented to the end user during validation
	TermsVersion int32 `json:"termsVersion"`
	// The date contact data was validated, defaults to current date and time
	ValidatedOn *time.Time `json:"validatedOn,omitempty"`
	// The IP address of the client used to validate the contact
	ValidatedBy string `json:"validatedBy"`
}

type _ContactValidationCommand ContactValidationCommand

// NewContactValidationCommand returns a ContactValidationCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactValidationCommand(category string, termsVersion int32, validatedBy string) *ContactValidationCommand {
	this := ContactValidationCommand{}
	this.Category = category
	this.TermsVersion = termsVersion
	this.ValidatedBy = validatedBy
	return &this
}

// GetCategory returns the Category field value
func (o *ContactValidationCommand) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Category
}

// SetCategory sets field value
func (o *ContactValidationCommand) SetCategory(v string) {
	o.Category = v
}

// GetTermsVersion returns the TermsVersion field value
func (o *ContactValidationCommand) GetTermsVersion() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.TermsVersion
}

// SetTermsVersion sets field value
func (o *ContactValidationCommand) SetTermsVersion(v int32) {
	o.TermsVersion = v
}

// GetValidatedOn returns the ValidatedOn field value if set, zero value otherwise.
func (o *ContactValidationCommand) GetValidatedOn() time.Time {
	if o == nil || isNil(o.ValidatedOn) {
		var ret time.Time
		return ret
	}
	return *o.ValidatedOn
}

// SetValidatedOn sets the ValidatedOn field.
func (o *ContactValidationCommand) SetValidatedOn(v time.Time) {
	o.ValidatedOn = &v
}

// GetValidatedBy returns the ValidatedBy field value
func (o *ContactValidationCommand) GetValidatedBy() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ValidatedBy
}

// SetValidatedBy sets field value
func (o *ContactValidationCommand) SetValidatedBy(v string) {
	o.ValidatedBy = v
}

func (o ContactValidationCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactValidationCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["category"] = o.Category
	toSerialize["termsVersion"] = o.TermsVersion
	if !isNil(o.ValidatedOn) {
		toSerialize["validatedOn"] = o.ValidatedOn
	}
	toSerialize["validatedBy"] = o.ValidatedBy
	return toSerialize, nil
}

func (o *ContactValidationCommand) UnmarshalJSON(data []byte) (err error) {
	varContactValidationCommand := _ContactValidationCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactValidationCommand)

	if err != nil {
		return err
	}

	*o = ContactValidationCommand(varContactValidationCommand)

	return err
}
