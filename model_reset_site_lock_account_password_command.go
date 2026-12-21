// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ResetSiteLockAccountPasswordCommand Command to reset a SiteLock account password.
type ResetSiteLockAccountPasswordCommand struct {
	// The new password, required. It may contain letters A-Z (both upper and lower case), numbers 0-9 and the special characters @#$&+=!_-.*<>;[]{}\|
	Password *string `json:"password,omitempty"`
}

// NewResetSiteLockAccountPasswordCommand returns a ResetSiteLockAccountPasswordCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewResetSiteLockAccountPasswordCommand() *ResetSiteLockAccountPasswordCommand {
	this := ResetSiteLockAccountPasswordCommand{}
	return &this
}

// GetPassword returns the Password field value if set, zero value otherwise.
func (o *ResetSiteLockAccountPasswordCommand) GetPassword() string {
	if o == nil || isNil(o.Password) {
		var ret string
		return ret
	}
	return *o.Password
}

// SetPassword sets the Password field.
func (o *ResetSiteLockAccountPasswordCommand) SetPassword(v string) {
	o.Password = &v
}

func (o ResetSiteLockAccountPasswordCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ResetSiteLockAccountPasswordCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Password) {
		toSerialize["password"] = o.Password
	}
	return toSerialize, nil
}
