// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UpdateUserCommand The command of a user update process.
type UpdateUserCommand struct {
	FullName  *string   `json:"fullName,omitempty"`
	Email     *string   `json:"email,omitempty"`
	Customer  string    `json:"customer"`
	Language  *Language `json:"language,omitempty"`
	API       *bool     `json:"api,omitempty"`
	Web       *bool     `json:"web,omitempty"`
	Isproxy   *bool     `json:"isproxy,omitempty"`
	Roles     []string  `json:"roles,omitempty"`
	Whitelist []string  `json:"whitelist,omitempty"`
	MfaForced *bool     `json:"mfaForced,omitempty"`
}

type _UpdateUserCommand UpdateUserCommand

// NewUpdateUserCommand returns a UpdateUserCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateUserCommand(customer string) *UpdateUserCommand {
	this := UpdateUserCommand{}
	this.Customer = customer
	return &this
}

// GetFullName returns the FullName field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetFullName() string {
	if o == nil || isNil(o.FullName) {
		var ret string
		return ret
	}
	return *o.FullName
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetCustomer returns the Customer field value
func (o *UpdateUserCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetLanguage returns the Language field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetLanguage() Language {
	if o == nil || isNil(o.Language) {
		var ret Language
		return ret
	}
	return *o.Language
}

// GetAPI returns the API field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetAPI() bool {
	if o == nil || isNil(o.API) {
		var ret bool
		return ret
	}
	return *o.API
}

// GetWeb returns the Web field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetWeb() bool {
	if o == nil || isNil(o.Web) {
		var ret bool
		return ret
	}
	return *o.Web
}

// GetIsproxy returns the Isproxy field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetIsproxy() bool {
	if o == nil || isNil(o.Isproxy) {
		var ret bool
		return ret
	}
	return *o.Isproxy
}

// GetRoles returns the Roles field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetRoles() []string {
	if o == nil || isNil(o.Roles) {
		var ret []string
		return ret
	}
	return o.Roles
}

// GetWhitelist returns the Whitelist field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetWhitelist() []string {
	if o == nil || isNil(o.Whitelist) {
		var ret []string
		return ret
	}
	return o.Whitelist
}

// GetMfaForced returns the MfaForced field value if set, zero value otherwise.
func (o *UpdateUserCommand) GetMfaForced() bool {
	if o == nil || isNil(o.MfaForced) {
		var ret bool
		return ret
	}
	return *o.MfaForced
}

func (o UpdateUserCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateUserCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.FullName) {
		toSerialize["fullName"] = o.FullName
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	toSerialize["customer"] = o.Customer
	if !isNil(o.Language) {
		toSerialize["language"] = o.Language
	}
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

func (o *UpdateUserCommand) UnmarshalJSON(data []byte) (err error) {
	varUpdateUserCommand := _UpdateUserCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varUpdateUserCommand)

	if err != nil {
		return err
	}

	*o = UpdateUserCommand(varUpdateUserCommand)

	return err
}
