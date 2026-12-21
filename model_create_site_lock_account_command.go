// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateSiteLockAccountCommand Command to create a SiteLock account.
type CreateSiteLockAccountCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The brand to link the account to
	Brand *string `json:"brand,omitempty"`
	// The email address of the account
	Email string `json:"email"`
	// The password for the account, generated when not supplied
	Password *string `json:"password,omitempty"`
	// The language of the account
	// The api's default is EN: the client does not send it for you.
	Language *SiteLockLanguage `json:"language,omitempty"`
	// The domain name of the first site
	DomainName string `json:"domainName"`
	// The SiteLock plan for the first site
	Plan string `json:"plan"`
}

type _CreateSiteLockAccountCommand CreateSiteLockAccountCommand

// NewCreateSiteLockAccountCommand returns a CreateSiteLockAccountCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateSiteLockAccountCommand(email string, domainName string, plan string) *CreateSiteLockAccountCommand {
	this := CreateSiteLockAccountCommand{}
	this.Email = email
	this.DomainName = domainName
	this.Plan = plan
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *CreateSiteLockAccountCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *CreateSiteLockAccountCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *CreateSiteLockAccountCommand) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// SetBrand sets the Brand field.
func (o *CreateSiteLockAccountCommand) SetBrand(v string) {
	o.Brand = &v
}

// GetEmail returns the Email field value
func (o *CreateSiteLockAccountCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// SetEmail sets field value
func (o *CreateSiteLockAccountCommand) SetEmail(v string) {
	o.Email = v
}

// GetPassword returns the Password field value if set, zero value otherwise.
func (o *CreateSiteLockAccountCommand) GetPassword() string {
	if o == nil || isNil(o.Password) {
		var ret string
		return ret
	}
	return *o.Password
}

// SetPassword sets the Password field.
func (o *CreateSiteLockAccountCommand) SetPassword(v string) {
	o.Password = &v
}

// GetLanguage returns the Language field value if set, zero value otherwise.
func (o *CreateSiteLockAccountCommand) GetLanguage() SiteLockLanguage {
	if o == nil || isNil(o.Language) {
		var ret SiteLockLanguage
		return ret
	}
	return *o.Language
}

// SetLanguage sets the Language field.
func (o *CreateSiteLockAccountCommand) SetLanguage(v SiteLockLanguage) {
	o.Language = &v
}

// GetDomainName returns the DomainName field value
func (o *CreateSiteLockAccountCommand) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// SetDomainName sets field value
func (o *CreateSiteLockAccountCommand) SetDomainName(v string) {
	o.DomainName = v
}

// GetPlan returns the Plan field value
func (o *CreateSiteLockAccountCommand) GetPlan() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Plan
}

// SetPlan sets field value
func (o *CreateSiteLockAccountCommand) SetPlan(v string) {
	o.Plan = v
}

func (o CreateSiteLockAccountCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateSiteLockAccountCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	toSerialize["email"] = o.Email
	if !isNil(o.Password) {
		toSerialize["password"] = o.Password
	}
	if !isNil(o.Language) {
		toSerialize["language"] = o.Language
	}
	toSerialize["domainName"] = o.DomainName
	toSerialize["plan"] = o.Plan
	return toSerialize, nil
}

func (o *CreateSiteLockAccountCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateSiteLockAccountCommand := _CreateSiteLockAccountCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateSiteLockAccountCommand)

	if err != nil {
		return err
	}

	*o = CreateSiteLockAccountCommand(varCreateSiteLockAccountCommand)

	return err
}
