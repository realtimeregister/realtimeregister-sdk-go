// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// CreateNotificationRuleCommand The command of a notificationRule create process.
type CreateNotificationRuleCommand struct {
	Methods []CreateNotificationRuleCommandMethod `json:"methods,omitempty"`
}

// NewCreateNotificationRuleCommand returns a CreateNotificationRuleCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateNotificationRuleCommand() *CreateNotificationRuleCommand {
	this := CreateNotificationRuleCommand{}
	return &this
}

// GetMethods returns the Methods field value if set, zero value otherwise.
func (o *CreateNotificationRuleCommand) GetMethods() []CreateNotificationRuleCommandMethod {
	if o == nil || isNil(o.Methods) {
		var ret []CreateNotificationRuleCommandMethod
		return ret
	}
	return o.Methods
}

func (o CreateNotificationRuleCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateNotificationRuleCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Methods) {
		toSerialize["methods"] = o.Methods
	}
	return toSerialize, nil
}
