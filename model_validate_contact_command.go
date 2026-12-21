// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ValidateContactCommand Command to validate a contact.
type ValidateContactCommand struct {
	// List of categories to validate, may be omitted when verifications are given
	Categories []string `json:"categories,omitempty"`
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
	return toSerialize, nil
}
