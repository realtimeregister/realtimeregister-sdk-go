// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ContactRegistryAccount The contact object at a registry
type ContactRegistryAccount struct {
	// The contact ID at the registry
	ID string `json:"id"`
	// The auth code of the contact
	AuthCode *string `json:"authCode,omitempty"`
	// The registry Repository Object Identifier
	Roid *string `json:"roid,omitempty"`
	// The allowed usages for this contact
	IntendedUsage []string `json:"intendedUsage,omitempty"`
	// The registry
	Registry string `json:"registry"`
	// The registry account
	RegistryAccount string `json:"registryAccount"`
}

type _ContactRegistryAccount ContactRegistryAccount

// NewContactRegistryAccount returns a ContactRegistryAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactRegistryAccount(iD string, registry string, registryAccount string) *ContactRegistryAccount {
	this := ContactRegistryAccount{}
	this.ID = iD
	this.Registry = registry
	this.RegistryAccount = registryAccount
	return &this
}

// GetID returns the ID field value
func (o *ContactRegistryAccount) GetID() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ID
}

// GetAuthCode returns the AuthCode field value if set, zero value otherwise.
func (o *ContactRegistryAccount) GetAuthCode() string {
	if o == nil || isNil(o.AuthCode) {
		var ret string
		return ret
	}
	return *o.AuthCode
}

// GetRoid returns the Roid field value if set, zero value otherwise.
func (o *ContactRegistryAccount) GetRoid() string {
	if o == nil || isNil(o.Roid) {
		var ret string
		return ret
	}
	return *o.Roid
}

// GetIntendedUsage returns the IntendedUsage field value if set, zero value otherwise.
func (o *ContactRegistryAccount) GetIntendedUsage() []string {
	if o == nil || isNil(o.IntendedUsage) {
		var ret []string
		return ret
	}
	return o.IntendedUsage
}

// GetRegistry returns the Registry field value
func (o *ContactRegistryAccount) GetRegistry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registry
}

// GetRegistryAccount returns the RegistryAccount field value
func (o *ContactRegistryAccount) GetRegistryAccount() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegistryAccount
}

func (o ContactRegistryAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactRegistryAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	if !isNil(o.AuthCode) {
		toSerialize["authCode"] = o.AuthCode
	}
	if !isNil(o.Roid) {
		toSerialize["roid"] = o.Roid
	}
	if !isNil(o.IntendedUsage) {
		toSerialize["intendedUsage"] = o.IntendedUsage
	}
	toSerialize["registry"] = o.Registry
	toSerialize["registryAccount"] = o.RegistryAccount
	return toSerialize, nil
}

func (o *ContactRegistryAccount) UnmarshalJSON(data []byte) (err error) {
	varContactRegistryAccount := _ContactRegistryAccount{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactRegistryAccount)

	if err != nil {
		return err
	}

	*o = ContactRegistryAccount(varContactRegistryAccount)

	return err
}
