// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateContactCommand Command to create a contact.
type CreateContactCommand struct {
	// The brand to link the contact to, defaults to the brand "default"
	Brand *string `json:"brand,omitempty"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The name of the person
	Name string `json:"name"`
	// The address lines
	AddressLine []string `json:"addressLine"`
	// Postal code
	PostalCode string `json:"postalCode"`
	// The city
	City string `json:"city"`
	// The state
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country string `json:"country"`
	// The email address
	Email string `json:"email"`
	// The voice telephone number, E164a format, eg: +31.384530759
	Voice string `json:"voice"`
	// The fax telephone number, E164a format, eg: +31.384530759
	Fax *string `json:"fax,omitempty"`
	// List of categories that have been validated. Only available on accounts with the applicable agreement, and requires the CONTACT_VALIDATION permission.
	Validations []ContactValidationCommand `json:"validations,omitempty"`
	// List of fields you wish to disclose (in RDAP) where this contact is used. Country and state are always publicly available.
	DisclosedFields []DisclosedField `json:"disclosedFields,omitempty"`
	// Verifications performed for this contact. Requires the CONTACT_VERIFICATION permission.
	Verifications []ContactVerificationCommand `json:"verifications,omitempty"`
}

type _CreateContactCommand CreateContactCommand

// NewCreateContactCommand returns a CreateContactCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateContactCommand(name string, addressLine []string, postalCode string, city string, country string, email string, voice string) *CreateContactCommand {
	this := CreateContactCommand{}
	this.Name = name
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	return &this
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *CreateContactCommand) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// SetBrand sets the Brand field.
func (o *CreateContactCommand) SetBrand(v string) {
	o.Brand = &v
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *CreateContactCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *CreateContactCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetName returns the Name field value
func (o *CreateContactCommand) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// SetName sets field value
func (o *CreateContactCommand) SetName(v string) {
	o.Name = v
}

// GetAddressLine returns the AddressLine field value
func (o *CreateContactCommand) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// SetAddressLine sets field value
func (o *CreateContactCommand) SetAddressLine(v []string) {
	o.AddressLine = v
}

// GetPostalCode returns the PostalCode field value
func (o *CreateContactCommand) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// SetPostalCode sets field value
func (o *CreateContactCommand) SetPostalCode(v string) {
	o.PostalCode = v
}

// GetCity returns the City field value
func (o *CreateContactCommand) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// SetCity sets field value
func (o *CreateContactCommand) SetCity(v string) {
	o.City = v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *CreateContactCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *CreateContactCommand) SetState(v string) {
	o.State = &v
}

// GetCountry returns the Country field value
func (o *CreateContactCommand) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// SetCountry sets field value
func (o *CreateContactCommand) SetCountry(v string) {
	o.Country = v
}

// GetEmail returns the Email field value
func (o *CreateContactCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// SetEmail sets field value
func (o *CreateContactCommand) SetEmail(v string) {
	o.Email = v
}

// GetVoice returns the Voice field value
func (o *CreateContactCommand) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// SetVoice sets field value
func (o *CreateContactCommand) SetVoice(v string) {
	o.Voice = v
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *CreateContactCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// SetFax sets the Fax field.
func (o *CreateContactCommand) SetFax(v string) {
	o.Fax = &v
}

// GetValidations returns the Validations field value if set, zero value otherwise.
func (o *CreateContactCommand) GetValidations() []ContactValidationCommand {
	if o == nil || isNil(o.Validations) {
		var ret []ContactValidationCommand
		return ret
	}
	return o.Validations
}

// SetValidations sets the Validations field.
func (o *CreateContactCommand) SetValidations(v []ContactValidationCommand) {
	o.Validations = v
}

// GetDisclosedFields returns the DisclosedFields field value if set, zero value otherwise.
func (o *CreateContactCommand) GetDisclosedFields() []DisclosedField {
	if o == nil || isNil(o.DisclosedFields) {
		var ret []DisclosedField
		return ret
	}
	return o.DisclosedFields
}

// SetDisclosedFields sets the DisclosedFields field.
func (o *CreateContactCommand) SetDisclosedFields(v []DisclosedField) {
	o.DisclosedFields = v
}

// GetVerifications returns the Verifications field value if set, zero value otherwise.
func (o *CreateContactCommand) GetVerifications() []ContactVerificationCommand {
	if o == nil || isNil(o.Verifications) {
		var ret []ContactVerificationCommand
		return ret
	}
	return o.Verifications
}

// SetVerifications sets the Verifications field.
func (o *CreateContactCommand) SetVerifications(v []ContactVerificationCommand) {
	o.Verifications = v
}

func (o CreateContactCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateContactCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	toSerialize["name"] = o.Name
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
	if !isNil(o.Validations) {
		toSerialize["validations"] = o.Validations
	}
	if !isNil(o.DisclosedFields) {
		toSerialize["disclosedFields"] = o.DisclosedFields
	}
	if !isNil(o.Verifications) {
		toSerialize["verifications"] = o.Verifications
	}
	return toSerialize, nil
}

func (o *CreateContactCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateContactCommand := _CreateContactCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateContactCommand)

	if err != nil {
		return err
	}

	*o = CreateContactCommand(varCreateContactCommand)

	return err
}
