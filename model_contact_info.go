// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ContactInfo A contact as known at the registry
type ContactInfo struct {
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
	// Registry specific contact properties, keyed by registry name
	Properties map[string]map[string]string `json:"properties,omitempty"`
	// The postal info type of this contact
	PostalInfoType *PostalInfoType `json:"postalInfoType,omitempty"`
	// The internationalized postal info, when the contact itself is localized
	InternationalizedPostalInfo *ContactInfo `json:"internationalizedPostalInfo,omitempty"`
	// The status of the contact
	Status []ContactStatus `json:"status,omitempty"`
	// Registry contact id
	ID string `json:"id"`
	// Registry contact auth code, when the registry has one
	Authcode *string `json:"authcode,omitempty"`
	// Registrar of contact
	Registrar *string `json:"registrar,omitempty"`
}

type _ContactInfo ContactInfo

// NewContactInfo returns a ContactInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactInfo(iD string) *ContactInfo {
	this := ContactInfo{}
	this.ID = iD
	return &this
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *ContactInfo) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ContactInfo) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *ContactInfo) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *ContactInfo) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *ContactInfo) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *ContactInfo) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *ContactInfo) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *ContactInfo) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *ContactInfo) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *ContactInfo) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *ContactInfo) GetProperties() map[string]map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]map[string]string
		return ret
	}
	return o.Properties
}

// GetPostalInfoType returns the PostalInfoType field value if set, zero value otherwise.
func (o *ContactInfo) GetPostalInfoType() PostalInfoType {
	if o == nil || isNil(o.PostalInfoType) {
		var ret PostalInfoType
		return ret
	}
	return *o.PostalInfoType
}

// GetInternationalizedPostalInfo returns the InternationalizedPostalInfo field value if set, zero value otherwise.
func (o *ContactInfo) GetInternationalizedPostalInfo() ContactInfo {
	if o == nil || isNil(o.InternationalizedPostalInfo) {
		var ret ContactInfo
		return ret
	}
	return *o.InternationalizedPostalInfo
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *ContactInfo) GetStatus() []ContactStatus {
	if o == nil || isNil(o.Status) {
		var ret []ContactStatus
		return ret
	}
	return o.Status
}

// GetID returns the ID field value
func (o *ContactInfo) GetID() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ID
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *ContactInfo) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetRegistrar returns the Registrar field value if set, zero value otherwise.
func (o *ContactInfo) GetRegistrar() string {
	if o == nil || isNil(o.Registrar) {
		var ret string
		return ret
	}
	return *o.Registrar
}

func (o ContactInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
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
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	if !isNil(o.PostalInfoType) {
		toSerialize["postalInfoType"] = o.PostalInfoType
	}
	if !isNil(o.InternationalizedPostalInfo) {
		toSerialize["internationalizedPostalInfo"] = o.InternationalizedPostalInfo
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	toSerialize["id"] = o.ID
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.Registrar) {
		toSerialize["registrar"] = o.Registrar
	}
	return toSerialize, nil
}

func (o *ContactInfo) UnmarshalJSON(data []byte) (err error) {
	varContactInfo := _ContactInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactInfo)

	if err != nil {
		return err
	}

	*o = ContactInfo(varContactInfo)

	return err
}
