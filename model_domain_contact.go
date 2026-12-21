// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainContact A contact linked to a domain in a specific role.
type DomainContact struct {
	// The role for the contact
	Role ContactRole `json:"role"`
	// The contact handle
	Handle string `json:"handle"`
}

type _DomainContact DomainContact

// NewDomainContact returns a DomainContact with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainContact(role ContactRole, handle string) *DomainContact {
	this := DomainContact{}
	this.Role = role
	this.Handle = handle
	return &this
}

// GetRole returns the Role field value
func (o *DomainContact) GetRole() ContactRole {
	if o == nil {
		var ret ContactRole
		return ret
	}

	return o.Role
}

// SetRole sets field value
func (o *DomainContact) SetRole(v ContactRole) {
	o.Role = v
}

// GetHandle returns the Handle field value
func (o *DomainContact) GetHandle() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Handle
}

// SetHandle sets field value
func (o *DomainContact) SetHandle(v string) {
	o.Handle = v
}

func (o DomainContact) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainContact) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["role"] = o.Role
	toSerialize["handle"] = o.Handle
	return toSerialize, nil
}

func (o *DomainContact) UnmarshalJSON(data []byte) (err error) {
	varDomainContact := _DomainContact{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainContact)

	if err != nil {
		return err
	}

	*o = DomainContact(varDomainContact)

	return err
}
