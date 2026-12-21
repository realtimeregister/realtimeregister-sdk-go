// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateUserCommand The command of a user create process.
type CreateUserCommand struct {
	FullName  string   `json:"fullName"`
	Email     string   `json:"email"`
	Language  Language `json:"language"`
	API       *bool    `json:"api,omitempty"`
	Web       *bool    `json:"web,omitempty"`
	Isproxy   *bool    `json:"isproxy,omitempty"`
	Roles     []string `json:"roles,omitempty"`
	Whitelist []string `json:"whitelist,omitempty"`
	MfaForced *bool    `json:"mfaForced,omitempty"`
}

type _CreateUserCommand CreateUserCommand

// NewCreateUserCommand returns a CreateUserCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateUserCommand(fullName string, email string, language Language) *CreateUserCommand {
	this := CreateUserCommand{}
	this.FullName = fullName
	this.Email = email
	this.Language = language
	return &this
}

// GetFullName returns the FullName field value
func (o *CreateUserCommand) GetFullName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.FullName
}

// GetEmail returns the Email field value
func (o *CreateUserCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// GetLanguage returns the Language field value
func (o *CreateUserCommand) GetLanguage() Language {
	if o == nil {
		var ret Language
		return ret
	}

	return o.Language
}

// GetAPI returns the API field value if set, zero value otherwise.
func (o *CreateUserCommand) GetAPI() bool {
	if o == nil || isNil(o.API) {
		var ret bool
		return ret
	}
	return *o.API
}

// GetWeb returns the Web field value if set, zero value otherwise.
func (o *CreateUserCommand) GetWeb() bool {
	if o == nil || isNil(o.Web) {
		var ret bool
		return ret
	}
	return *o.Web
}

// GetIsproxy returns the Isproxy field value if set, zero value otherwise.
func (o *CreateUserCommand) GetIsproxy() bool {
	if o == nil || isNil(o.Isproxy) {
		var ret bool
		return ret
	}
	return *o.Isproxy
}

// GetRoles returns the Roles field value if set, zero value otherwise.
func (o *CreateUserCommand) GetRoles() []string {
	if o == nil || isNil(o.Roles) {
		var ret []string
		return ret
	}
	return o.Roles
}

// GetWhitelist returns the Whitelist field value if set, zero value otherwise.
func (o *CreateUserCommand) GetWhitelist() []string {
	if o == nil || isNil(o.Whitelist) {
		var ret []string
		return ret
	}
	return o.Whitelist
}

// GetMfaForced returns the MfaForced field value if set, zero value otherwise.
func (o *CreateUserCommand) GetMfaForced() bool {
	if o == nil || isNil(o.MfaForced) {
		var ret bool
		return ret
	}
	return *o.MfaForced
}

func (o CreateUserCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateUserCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["fullName"] = o.FullName
	toSerialize["email"] = o.Email
	toSerialize["language"] = o.Language
	if !isNil(o.API) {
		toSerialize["api"] = o.API
	}
	if !isNil(o.Web) {
		toSerialize["web"] = o.Web
	}
	if !isNil(o.Isproxy) {
		toSerialize["isproxy"] = o.Isproxy
	}
	if !isNil(o.Roles) {
		toSerialize["roles"] = o.Roles
	}
	if !isNil(o.Whitelist) {
		toSerialize["whitelist"] = o.Whitelist
	}
	if !isNil(o.MfaForced) {
		toSerialize["mfaForced"] = o.MfaForced
	}
	return toSerialize, nil
}

func (o *CreateUserCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateUserCommand := _CreateUserCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateUserCommand)

	if err != nil {
		return err
	}

	*o = CreateUserCommand(varCreateUserCommand)

	return err
}
