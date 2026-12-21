// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseContact A contact
//
// The shape a `fields` selection answers with: Contact with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Contact and its guarantees back.
type SparseContact struct {
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The brand the contact belongs to
	Brand *string `json:"brand,omitempty"`
	// The contact handle
	Handle *string `json:"handle,omitempty"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The name of the person
	Name *string `json:"name,omitempty"`
	// The address lines
	AddressLine []string `json:"addressLine,omitempty"`
	// The postal code
	PostalCode *string `json:"postalCode,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// The email address
	Email *string `json:"email,omitempty"`
	// The telephone number
	Voice *string `json:"voice,omitempty"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The date the contact was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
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

// NewSparseContact returns a SparseContact with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseContact() *SparseContact {
	this := SparseContact{}
	return &this
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseContact) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SparseContact) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetHandle returns the Handle field value if set, zero value otherwise.
func (o *SparseContact) GetHandle() string {
	if o == nil || isNil(o.Handle) {
		var ret string
		return ret
	}
	return *o.Handle
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SparseContact) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseContact) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *SparseContact) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *SparseContact) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *SparseContact) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *SparseContact) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *SparseContact) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *SparseContact) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *SparseContact) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *SparseContact) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseContact) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseContact) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetValidations returns the Validations field value if set, zero value otherwise.
func (o *SparseContact) GetValidations() []ContactValidation {
	if o == nil || isNil(o.Validations) {
		var ret []ContactValidation
		return ret
	}
	return o.Validations
}

// GetVerifications returns the Verifications field value if set, zero value otherwise.
func (o *SparseContact) GetVerifications() []ContactVerification {
	if o == nil || isNil(o.Verifications) {
		var ret []ContactVerification
		return ret
	}
	return o.Verifications
}

// GetDisclosedFields returns the DisclosedFields field value if set, zero value otherwise.
func (o *SparseContact) GetDisclosedFields() []DisclosedField {
	if o == nil || isNil(o.DisclosedFields) {
		var ret []DisclosedField
		return ret
	}
	return o.DisclosedFields
}

// GetRegistries returns the Registries field value if set, zero value otherwise.
func (o *SparseContact) GetRegistries() []string {
	if o == nil || isNil(o.Registries) {
		var ret []string
		return ret
	}
	return o.Registries
}

// GetRegistryAccounts returns the RegistryAccounts field value if set, zero value otherwise.
func (o *SparseContact) GetRegistryAccounts() []ContactRegistryAccount {
	if o == nil || isNil(o.RegistryAccounts) {
		var ret []ContactRegistryAccount
		return ret
	}
	return o.RegistryAccounts
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *SparseContact) GetProperties() map[string]map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]map[string]string
		return ret
	}
	return o.Properties
}

func (o SparseContact) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseContact) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.Handle) {
		toSerialize["handle"] = o.Handle
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.AddressLine) {
		toSerialize["addressLine"] = o.AddressLine
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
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
