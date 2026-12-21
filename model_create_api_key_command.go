// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateAPIKeyCommand The command of a user createapikey process.
type CreateAPIKeyCommand struct {
	Customer    string  `json:"customer"`
	LoginName   string  `json:"loginName"`
	Description *string `json:"description,omitempty"`
	API         *bool   `json:"api,omitempty"`
	Isproxy     *bool   `json:"isproxy,omitempty"`
}

type _CreateApiKeyCommand CreateAPIKeyCommand

// NewCreateAPIKeyCommand returns a CreateAPIKeyCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateAPIKeyCommand(customer string, loginName string) *CreateAPIKeyCommand {
	this := CreateAPIKeyCommand{}
	this.Customer = customer
	this.LoginName = loginName
	return &this
}

// GetCustomer returns the Customer field value
func (o *CreateAPIKeyCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetLoginName returns the LoginName field value
func (o *CreateAPIKeyCommand) GetLoginName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LoginName
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateAPIKeyCommand) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetAPI returns the API field value if set, zero value otherwise.
func (o *CreateAPIKeyCommand) GetAPI() bool {
	if o == nil || isNil(o.API) {
		var ret bool
		return ret
	}
	return *o.API
}

// GetIsproxy returns the Isproxy field value if set, zero value otherwise.
func (o *CreateAPIKeyCommand) GetIsproxy() bool {
	if o == nil || isNil(o.Isproxy) {
		var ret bool
		return ret
	}
	return *o.Isproxy
}

func (o CreateAPIKeyCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateAPIKeyCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["loginName"] = o.LoginName
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !isNil(o.API) {
		toSerialize["api"] = o.API
	}
	if !isNil(o.Isproxy) {
		toSerialize["isproxy"] = o.Isproxy
	}
	return toSerialize, nil
}

func (o *CreateAPIKeyCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateApiKeyCommand := _CreateApiKeyCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateApiKeyCommand)

	if err != nil {
		return err
	}

	*o = CreateAPIKeyCommand(varCreateApiKeyCommand)

	return err
}
