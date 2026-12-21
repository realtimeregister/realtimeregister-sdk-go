// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// AddWebAuthnCommand The command of a user addwebauthn process.
type AddWebAuthnCommand struct {
	Description *string `json:"description,omitempty"`
}

// NewAddWebAuthnCommand returns a AddWebAuthnCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAddWebAuthnCommand() *AddWebAuthnCommand {
	this := AddWebAuthnCommand{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AddWebAuthnCommand) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

func (o AddWebAuthnCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AddWebAuthnCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	return toSerialize, nil
}
