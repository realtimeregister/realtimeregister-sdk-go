// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateNotificationRuleCommand The command of a notificationRule update process.
type UpdateNotificationRuleCommand struct {
	Methods []UpdateNotificationRuleCommandMethod `json:"methods,omitempty"`
}

// NewUpdateNotificationRuleCommand returns a UpdateNotificationRuleCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateNotificationRuleCommand() *UpdateNotificationRuleCommand {
	this := UpdateNotificationRuleCommand{}
	return &this
}

// GetMethods returns the Methods field value if set, zero value otherwise.
func (o *UpdateNotificationRuleCommand) GetMethods() []UpdateNotificationRuleCommandMethod {
	if o == nil || isNil(o.Methods) {
		var ret []UpdateNotificationRuleCommandMethod
		return ret
	}
	return o.Methods
}

func (o UpdateNotificationRuleCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateNotificationRuleCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Methods) {
		toSerialize["methods"] = o.Methods
	}
	return toSerialize, nil
}
