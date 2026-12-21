// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// RegistrantRestrictions Restrictions on the registrant contact
type RegistrantRestrictions struct {
	// Is the contact required to be an organization
	OrganizationRequired bool `json:"organizationRequired"`
	// Is the contact allowed to be an organization
	OrganizationAllowed bool `json:"organizationAllowed"`
	// The countries allowed for the contact
	AllowedCountries []string `json:"allowedCountries,omitempty"`
	// The scope for the usage of this contact
	Scope ContactScope `json:"scope"`
}

type _RegistrantRestrictions RegistrantRestrictions

// NewRegistrantRestrictions returns a RegistrantRestrictions with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRegistrantRestrictions(organizationRequired bool, organizationAllowed bool, scope ContactScope) *RegistrantRestrictions {
	this := RegistrantRestrictions{}
	this.OrganizationRequired = organizationRequired
	this.OrganizationAllowed = organizationAllowed
	this.Scope = scope
	return &this
}

// GetOrganizationRequired returns the OrganizationRequired field value
func (o *RegistrantRestrictions) GetOrganizationRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.OrganizationRequired
}

// GetOrganizationAllowed returns the OrganizationAllowed field value
func (o *RegistrantRestrictions) GetOrganizationAllowed() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.OrganizationAllowed
}

// GetAllowedCountries returns the AllowedCountries field value if set, zero value otherwise.
func (o *RegistrantRestrictions) GetAllowedCountries() []string {
	if o == nil || isNil(o.AllowedCountries) {
		var ret []string
		return ret
	}
	return o.AllowedCountries
}

// GetScope returns the Scope field value
func (o *RegistrantRestrictions) GetScope() ContactScope {
	if o == nil {
		var ret ContactScope
		return ret
	}

	return o.Scope
}

func (o RegistrantRestrictions) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RegistrantRestrictions) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["organizationRequired"] = o.OrganizationRequired
	toSerialize["organizationAllowed"] = o.OrganizationAllowed
	if !isNil(o.AllowedCountries) {
		toSerialize["allowedCountries"] = o.AllowedCountries
	}
	toSerialize["scope"] = o.Scope
	return toSerialize, nil
}

func (o *RegistrantRestrictions) UnmarshalJSON(data []byte) (err error) {
	varRegistrantRestrictions := _RegistrantRestrictions{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRegistrantRestrictions)

	if err != nil {
		return err
	}

	*o = RegistrantRestrictions(varRegistrantRestrictions)

	return err
}
