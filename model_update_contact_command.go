// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateContactCommand Command to update a contact.
type UpdateContactCommand struct {
	// The brand to link the contact to
	Brand *string `json:"brand,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// The email address
	Email *string `json:"email,omitempty"`
	// The fax telephone number, E164a format, eg: +31.384530759
	Fax *string `json:"fax,omitempty"`
	// The name of the person
	Name *string `json:"name,omitempty"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The address lines
	AddressLine []string `json:"addressLine,omitempty"`
	// Postal code
	PostalCode *string `json:"postalCode,omitempty"`
	// The state
	State *string `json:"state,omitempty"`
	// The voice telephone number, E164a format, eg: +31.384530759
	Voice *string `json:"voice,omitempty"`
	// List of categories that have been validated. Only available on accounts with the applicable agreement, and requires the CONTACT_VALIDATION permission.
	Validations []ContactValidationCommand `json:"validations,omitempty"`
	// Indicates for whom you are acting as a designated agent
	DesignatedAgent *ApprovalType `json:"designatedAgent,omitempty"`
	// List of fields you wish to disclose (in RDAP) where this contact is used. Country and state are always publicly available.
	DisclosedFields []DisclosedField `json:"disclosedFields,omitempty"`
	// Verifications performed for this contact. Requires the CONTACT_VERIFICATION permission.
	Verifications []ContactVerificationCommand `json:"verifications,omitempty"`
}

// NewUpdateContactCommand returns a UpdateContactCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateContactCommand() *UpdateContactCommand {
	this := UpdateContactCommand{}
	return &this
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// SetBrand sets the Brand field.
func (o *UpdateContactCommand) SetBrand(v string) {
	o.Brand = &v
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// SetCity sets the City field.
func (o *UpdateContactCommand) SetCity(v string) {
	o.City = &v
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// SetCountry sets the Country field.
func (o *UpdateContactCommand) SetCountry(v string) {
	o.Country = &v
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// SetEmail sets the Email field.
func (o *UpdateContactCommand) SetEmail(v string) {
	o.Email = &v
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// SetFax sets the Fax field.
func (o *UpdateContactCommand) SetFax(v string) {
	o.Fax = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// SetName sets the Name field.
func (o *UpdateContactCommand) SetName(v string) {
	o.Name = &v
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *UpdateContactCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// SetAddressLine sets the AddressLine field.
func (o *UpdateContactCommand) SetAddressLine(v []string) {
	o.AddressLine = v
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// SetPostalCode sets the PostalCode field.
func (o *UpdateContactCommand) SetPostalCode(v string) {
	o.PostalCode = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *UpdateContactCommand) SetState(v string) {
	o.State = &v
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// SetVoice sets the Voice field.
func (o *UpdateContactCommand) SetVoice(v string) {
	o.Voice = &v
}

// GetValidations returns the Validations field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetValidations() []ContactValidationCommand {
	if o == nil || isNil(o.Validations) {
		var ret []ContactValidationCommand
		return ret
	}
	return o.Validations
}

// SetValidations sets the Validations field.
func (o *UpdateContactCommand) SetValidations(v []ContactValidationCommand) {
	o.Validations = v
}

// GetDesignatedAgent returns the DesignatedAgent field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.DesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.DesignatedAgent
}

// SetDesignatedAgent sets the DesignatedAgent field.
func (o *UpdateContactCommand) SetDesignatedAgent(v ApprovalType) {
	o.DesignatedAgent = &v
}

// GetDisclosedFields returns the DisclosedFields field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetDisclosedFields() []DisclosedField {
	if o == nil || isNil(o.DisclosedFields) {
		var ret []DisclosedField
		return ret
	}
	return o.DisclosedFields
}

// SetDisclosedFields sets the DisclosedFields field.
func (o *UpdateContactCommand) SetDisclosedFields(v []DisclosedField) {
	o.DisclosedFields = v
}

// GetVerifications returns the Verifications field value if set, zero value otherwise.
func (o *UpdateContactCommand) GetVerifications() []ContactVerificationCommand {
	if o == nil || isNil(o.Verifications) {
		var ret []ContactVerificationCommand
		return ret
	}
	return o.Verifications
}

// SetVerifications sets the Verifications field.
func (o *UpdateContactCommand) SetVerifications(v []ContactVerificationCommand) {
	o.Verifications = v
}

func (o UpdateContactCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateContactCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.AddressLine) {
		toSerialize["addressLine"] = o.AddressLine
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Validations) {
		toSerialize["validations"] = o.Validations
	}
	if !isNil(o.DesignatedAgent) {
		toSerialize["designatedAgent"] = o.DesignatedAgent
	}
	if !isNil(o.DisclosedFields) {
		toSerialize["disclosedFields"] = o.DisclosedFields
	}
	if !isNil(o.Verifications) {
		toSerialize["verifications"] = o.Verifications
	}
	return toSerialize, nil
}
