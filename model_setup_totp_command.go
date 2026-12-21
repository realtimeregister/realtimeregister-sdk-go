// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SetupTOTPCommand The command of a user setuptotp process.
type SetupTOTPCommand struct {
	Description *string `json:"description,omitempty"`
}

// NewSetupTOTPCommand returns a SetupTOTPCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSetupTOTPCommand() *SetupTOTPCommand {
	this := SetupTOTPCommand{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SetupTOTPCommand) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

func (o SetupTOTPCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetupTOTPCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	return toSerialize, nil
}
