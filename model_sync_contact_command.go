// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SyncContactCommand The command of a contact sync process.
type SyncContactCommand struct {
	RegistryName             *string `json:"registryName,omitempty"`
	RegistryAccountLoginName *string `json:"registryAccountLoginName,omitempty"`
	RegistryAccountContactID *string `json:"registryAccountContactId,omitempty"`
	Brand                    *string `json:"brand,omitempty"`
}

// NewSyncContactCommand returns a SyncContactCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSyncContactCommand() *SyncContactCommand {
	this := SyncContactCommand{}
	return &this
}

// GetRegistryName returns the RegistryName field value if set, zero value otherwise.
func (o *SyncContactCommand) GetRegistryName() string {
	if o == nil || isNil(o.RegistryName) {
		var ret string
		return ret
	}
	return *o.RegistryName
}

// GetRegistryAccountLoginName returns the RegistryAccountLoginName field value if set, zero value otherwise.
func (o *SyncContactCommand) GetRegistryAccountLoginName() string {
	if o == nil || isNil(o.RegistryAccountLoginName) {
		var ret string
		return ret
	}
	return *o.RegistryAccountLoginName
}

// GetRegistryAccountContactID returns the RegistryAccountContactID field value if set, zero value otherwise.
func (o *SyncContactCommand) GetRegistryAccountContactID() string {
	if o == nil || isNil(o.RegistryAccountContactID) {
		var ret string
		return ret
	}
	return *o.RegistryAccountContactID
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SyncContactCommand) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

func (o SyncContactCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SyncContactCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.RegistryName) {
		toSerialize["registryName"] = o.RegistryName
	}
	if !isNil(o.RegistryAccountLoginName) {
		toSerialize["registryAccountLoginName"] = o.RegistryAccountLoginName
	}
	if !isNil(o.RegistryAccountContactID) {
		toSerialize["registryAccountContactId"] = o.RegistryAccountContactID
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	return toSerialize, nil
}
