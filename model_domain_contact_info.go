// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainContactInfo A contact on the domain as known at the registry
type DomainContactInfo struct {
	// The role for the contact
	Role ContactRole `json:"role"`
	// The contact
	Contact *ContactInfo `json:"contact,omitempty"`
}

type _DomainContactInfo DomainContactInfo

// NewDomainContactInfo returns a DomainContactInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainContactInfo(role ContactRole) *DomainContactInfo {
	this := DomainContactInfo{}
	this.Role = role
	return &this
}

// GetRole returns the Role field value
func (o *DomainContactInfo) GetRole() ContactRole {
	if o == nil {
		var ret ContactRole
		return ret
	}

	return o.Role
}

// GetContact returns the Contact field value if set, zero value otherwise.
func (o *DomainContactInfo) GetContact() ContactInfo {
	if o == nil || isNil(o.Contact) {
		var ret ContactInfo
		return ret
	}
	return *o.Contact
}

func (o DomainContactInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainContactInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["role"] = o.Role
	if !isNil(o.Contact) {
		toSerialize["contact"] = o.Contact
	}
	return toSerialize, nil
}

func (o *DomainContactInfo) UnmarshalJSON(data []byte) (err error) {
	varDomainContactInfo := _DomainContactInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainContactInfo)

	if err != nil {
		return err
	}

	*o = DomainContactInfo(varDomainContactInfo)

	return err
}
