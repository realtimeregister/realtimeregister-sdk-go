// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Contact A contact
type Contact struct {
	// The customer handle
	Customer string `json:"customer"`
	// The brand the contact belongs to
	Brand string `json:"brand"`
	// The contact handle
	Handle string `json:"handle"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The name of the person
	Name string `json:"name"`
	// The address lines
	AddressLine []string `json:"addressLine"`
	// The postal code
	PostalCode string `json:"postalCode"`
	// The city
	City string `json:"city"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country string `json:"country"`
	// The email address
	Email string `json:"email"`
	// The telephone number
	Voice string `json:"voice"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The date the contact was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the contact was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// Categories the contact has validated
	Validations []ContactValidation `json:"validations,omitempty"`
	// Verifications performed for this contact
	Verifications []ContactVerification `json:"verifications,omitempty"`
	// The fields disclosed in public registry directories, left out when none are
	DisclosedFields []DisclosedField `json:"disclosedFields,omitempty"`
	// The names of the registries this contact is linked to
	Registries []string `json:"registries,omitempty"`
	// _Gateway_: The associated contact objects at registries
	RegistryAccounts []ContactRegistryAccount `json:"registryAccounts,omitempty"`
	// Contact registry properties, nested map of registry and the contact properties for that registry, left out when there are none
	Properties map[string]map[string]string `json:"properties,omitempty"`
}

type _Contact Contact

// NewContact returns a Contact with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContact(customer string, brand string, handle string, name string, addressLine []string, postalCode string, city string, country string, email string, voice string, createdDate time.Time) *Contact {
	this := Contact{}
	this.Customer = customer
	this.Brand = brand
	this.Handle = handle
	this.Name = name
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	this.CreatedDate = createdDate
	return &this
}

// GetCustomer returns the Customer field value
func (o *Contact) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetBrand returns the Brand field value
func (o *Contact) GetBrand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Brand
}

// GetHandle returns the Handle field value
func (o *Contact) GetHandle() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Handle
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *Contact) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetName returns the Name field value
func (o *Contact) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetAddressLine returns the AddressLine field value
func (o *Contact) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value
func (o *Contact) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// GetCity returns the City field value
func (o *Contact) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *Contact) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value
func (o *Contact) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// GetEmail returns the Email field value
func (o *Contact) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// GetVoice returns the Voice field value
func (o *Contact) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *Contact) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetCreatedDate returns the CreatedDate field value
func (o *Contact) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Contact) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetValidations returns the Validations field value if set, zero value otherwise.
func (o *Contact) GetValidations() []ContactValidation {
	if o == nil || isNil(o.Validations) {
		var ret []ContactValidation
		return ret
	}
	return o.Validations
}

// GetVerifications returns the Verifications field value if set, zero value otherwise.
func (o *Contact) GetVerifications() []ContactVerification {
	if o == nil || isNil(o.Verifications) {
		var ret []ContactVerification
		return ret
	}
	return o.Verifications
}

// GetDisclosedFields returns the DisclosedFields field value if set, zero value otherwise.
func (o *Contact) GetDisclosedFields() []DisclosedField {
	if o == nil || isNil(o.DisclosedFields) {
		var ret []DisclosedField
		return ret
	}
	return o.DisclosedFields
}

// GetRegistries returns the Registries field value if set, zero value otherwise.
func (o *Contact) GetRegistries() []string {
	if o == nil || isNil(o.Registries) {
		var ret []string
		return ret
	}
	return o.Registries
}

// GetRegistryAccounts returns the RegistryAccounts field value if set, zero value otherwise.
func (o *Contact) GetRegistryAccounts() []ContactRegistryAccount {
	if o == nil || isNil(o.RegistryAccounts) {
		var ret []ContactRegistryAccount
		return ret
	}
	return o.RegistryAccounts
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *Contact) GetProperties() map[string]map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]map[string]string
		return ret
	}
	return o.Properties
}

func (o Contact) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Contact) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["brand"] = o.Brand
	toSerialize["handle"] = o.Handle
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
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Validations) {
		toSerialize["validations"] = o.Validations
	}
	if !isNil(o.Verifications) {
		toSerialize["verifications"] = o.Verifications
	}
	if !isNil(o.DisclosedFields) {
		toSerialize["disclosedFields"] = o.DisclosedFields
	}
	if !isNil(o.Registries) {
		toSerialize["registries"] = o.Registries
	}
	if !isNil(o.RegistryAccounts) {
		toSerialize["registryAccounts"] = o.RegistryAccounts
	}
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	return toSerialize, nil
}

func (o *Contact) UnmarshalJSON(data []byte) (err error) {
	varContact := _Contact{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContact)

	if err != nil {
		return err
	}

	*o = Contact(varContact)

	return err
}
