// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ContactRestrictions Restrictions on a domain contact
type ContactRestrictions struct {
	// Minimum amount of contacts to be supplied
	Min int32 `json:"min"`
	// Maximum amount of contacts to be supplied
	Max int32 `json:"max"`
	// Whether the contact is required
	Required bool `json:"required"`
	// Is the contact required to be an organization
	OrganizationRequired bool `json:"organizationRequired"`
	// Is the contact allowed to be an organization
	OrganizationAllowed bool `json:"organizationAllowed"`
	// The countries allowed for the contact
	AllowedCountries []string `json:"allowedCountries,omitempty"`
	// The scope for the usage of this contact
	Scope ContactScope `json:"scope"`
}

type _ContactRestrictions ContactRestrictions

// NewContactRestrictions returns a ContactRestrictions with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactRestrictions(min int32, max int32, required bool, organizationRequired bool, organizationAllowed bool, scope ContactScope) *ContactRestrictions {
	this := ContactRestrictions{}
	this.Min = min
	this.Max = max
	this.Required = required
	this.OrganizationRequired = organizationRequired
	this.OrganizationAllowed = organizationAllowed
	this.Scope = scope
	return &this
}

// GetMin returns the Min field value
func (o *ContactRestrictions) GetMin() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Min
}

// GetMax returns the Max field value
func (o *ContactRestrictions) GetMax() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Max
}

// GetRequired returns the Required field value
func (o *ContactRestrictions) GetRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Required
}

// GetOrganizationRequired returns the OrganizationRequired field value
func (o *ContactRestrictions) GetOrganizationRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.OrganizationRequired
}

// GetOrganizationAllowed returns the OrganizationAllowed field value
func (o *ContactRestrictions) GetOrganizationAllowed() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.OrganizationAllowed
}

// GetAllowedCountries returns the AllowedCountries field value if set, zero value otherwise.
func (o *ContactRestrictions) GetAllowedCountries() []string {
	if o == nil || isNil(o.AllowedCountries) {
		var ret []string
		return ret
	}
	return o.AllowedCountries
}

// GetScope returns the Scope field value
func (o *ContactRestrictions) GetScope() ContactScope {
	if o == nil {
		var ret ContactScope
		return ret
	}

	return o.Scope
}

func (o ContactRestrictions) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactRestrictions) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["min"] = o.Min
	toSerialize["max"] = o.Max
	toSerialize["required"] = o.Required
	toSerialize["organizationRequired"] = o.OrganizationRequired
	toSerialize["organizationAllowed"] = o.OrganizationAllowed
	if !isNil(o.AllowedCountries) {
		toSerialize["allowedCountries"] = o.AllowedCountries
	}
	toSerialize["scope"] = o.Scope
	return toSerialize, nil
}

func (o *ContactRestrictions) UnmarshalJSON(data []byte) (err error) {
	varContactRestrictions := _ContactRestrictions{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varContactRestrictions)

	if err != nil {
		return err
	}

	*o = ContactRestrictions(varContactRestrictions)

	return err
}
