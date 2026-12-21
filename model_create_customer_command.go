// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateCustomerCommand The command of a customer create process.
type CreateCustomerCommand struct {
	Organization      string            `json:"organization"`
	OrganizationLatin *string           `json:"organizationLatin,omitempty"`
	Name              string            `json:"name"`
	Gender            *Gender           `json:"gender,omitempty"`
	AddressLine       []string          `json:"addressLine"`
	PostalCode        string            `json:"postalCode"`
	City              string            `json:"city"`
	State             *string           `json:"state,omitempty"`
	Country           string            `json:"country"`
	Email             string            `json:"email"`
	Voice             string            `json:"voice"`
	Fax               *string           `json:"fax,omitempty"`
	VATNumber         *string           `json:"vatNumber,omitempty"`
	Coc               *string           `json:"coc,omitempty"`
	Language          Language          `json:"language"`
	Features          []CustomerFeature `json:"features,omitempty"`
	Role              *string           `json:"role,omitempty"`
}

type _CreateCustomerCommand CreateCustomerCommand

// NewCreateCustomerCommand returns a CreateCustomerCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateCustomerCommand(organization string, name string, addressLine []string, postalCode string, city string, country string, email string, voice string, language Language) *CreateCustomerCommand {
	this := CreateCustomerCommand{}
	this.Organization = organization
	this.Name = name
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	this.Language = language
	return &this
}

// GetOrganization returns the Organization field value
func (o *CreateCustomerCommand) GetOrganization() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Organization
}

// GetOrganizationLatin returns the OrganizationLatin field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetOrganizationLatin() string {
	if o == nil || isNil(o.OrganizationLatin) {
		var ret string
		return ret
	}
	return *o.OrganizationLatin
}

// GetName returns the Name field value
func (o *CreateCustomerCommand) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetGender returns the Gender field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetGender() Gender {
	if o == nil || isNil(o.Gender) {
		var ret Gender
		return ret
	}
	return *o.Gender
}

// GetAddressLine returns the AddressLine field value
func (o *CreateCustomerCommand) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value
func (o *CreateCustomerCommand) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// GetCity returns the City field value
func (o *CreateCustomerCommand) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value
func (o *CreateCustomerCommand) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// GetEmail returns the Email field value
func (o *CreateCustomerCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// GetVoice returns the Voice field value
func (o *CreateCustomerCommand) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetVATNumber returns the VATNumber field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetVATNumber() string {
	if o == nil || isNil(o.VATNumber) {
		var ret string
		return ret
	}
	return *o.VATNumber
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// GetLanguage returns the Language field value
func (o *CreateCustomerCommand) GetLanguage() Language {
	if o == nil {
		var ret Language
		return ret
	}

	return o.Language
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetFeatures() []CustomerFeature {
	if o == nil || isNil(o.Features) {
		var ret []CustomerFeature
		return ret
	}
	return o.Features
}

// GetRole returns the Role field value if set, zero value otherwise.
func (o *CreateCustomerCommand) GetRole() string {
	if o == nil || isNil(o.Role) {
		var ret string
		return ret
	}
	return *o.Role
}

func (o CreateCustomerCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateCustomerCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["organization"] = o.Organization
	if !isNil(o.OrganizationLatin) {
		toSerialize["organizationLatin"] = o.OrganizationLatin
	}
	toSerialize["name"] = o.Name
	if !isNil(o.Gender) {
		toSerialize["gender"] = o.Gender
	}
	toSerialize["addressLine"] = o.AddressLine
	toSerialize["postalCode"] = o.PostalCode
	toSerialize["city"] = o.City
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	toSerialize["country"] = o.Country
	toSerialize["email"] = o.Email
	toSerialize["voice"] = o.Voice
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.VATNumber) {
		toSerialize["vatNumber"] = o.VATNumber
	}
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	toSerialize["language"] = o.Language
	if !isNil(o.Features) {
		toSerialize["features"] = o.Features
	}
	if !isNil(o.Role) {
		toSerialize["role"] = o.Role
	}
	return toSerialize, nil
}

func (o *CreateCustomerCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateCustomerCommand := _CreateCustomerCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateCustomerCommand)

	if err != nil {
		return err
	}

	*o = CreateCustomerCommand(varCreateCustomerCommand)

	return err
}
