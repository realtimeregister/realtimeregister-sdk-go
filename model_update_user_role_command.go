// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateUserRoleCommand The command of a userrole update process.
type UpdateUserRoleCommand struct {
	Description *string  `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// NewUpdateUserRoleCommand returns a UpdateUserRoleCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateUserRoleCommand() *UpdateUserRoleCommand {
	this := UpdateUserRoleCommand{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *UpdateUserRoleCommand) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetPermissions returns the Permissions field value if set, zero value otherwise.
func (o *UpdateUserRoleCommand) GetPermissions() []string {
	if o == nil || isNil(o.Permissions) {
		var ret []string
		return ret
	}
	return o.Permissions
}

func (o UpdateUserRoleCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateUserRoleCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !isNil(o.Permissions) {
		toSerialize["permissions"] = o.Permissions
	}
	return toSerialize, nil
}
