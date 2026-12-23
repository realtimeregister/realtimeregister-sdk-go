// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ValidateContactCommand Command to validate a contact.
type ValidateContactCommand struct {
	// List of categories to validate, may be omitted when verifications are given
	Categories []string `json:"categories,omitempty"`
	// List of verifications to request, may be omitted when categories are given
	Verifications []ValidateContactVerificationCommand `json:"verifications,omitempty"`
}

// NewValidateContactCommand returns a ValidateContactCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidateContactCommand() *ValidateContactCommand {
	this := ValidateContactCommand{}
	return &this
}

// GetCategories returns the Categories field value if set, zero value otherwise.
func (o *ValidateContactCommand) GetCategories() []string {
	if o == nil || isNil(o.Categories) {
		var ret []string
		return ret
	}
	return o.Categories
}

// SetCategories sets the Categories field.
func (o *ValidateContactCommand) SetCategories(v []string) {
	o.Categories = v
}

// GetVerifications returns the Verifications field value if set, zero value otherwise.
func (o *ValidateContactCommand) GetVerifications() []ValidateContactVerificationCommand {
	if o == nil || isNil(o.Verifications) {
		var ret []ValidateContactVerificationCommand
		return ret
	}
	return o.Verifications
}

// SetVerifications sets the Verifications field.
func (o *ValidateContactCommand) SetVerifications(v []ValidateContactVerificationCommand) {
	o.Verifications = v
}

func (o ValidateContactCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidateContactCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Categories) {
		toSerialize["categories"] = o.Categories
	}
	if !isNil(o.Verifications) {
		toSerialize["verifications"] = o.Verifications
	}
	return toSerialize, nil
}
