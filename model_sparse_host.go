// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseHost A host (name server).
//
// The shape a `fields` selection answers with: Host with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Host and its guarantees back.
type SparseHost struct {
	// The host name
	HostName *string `json:"hostName,omitempty"`
	// The date the host was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the host was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The IP addresses of the host, absent when it has none
	Addresses []HostAddress `json:"addresses,omitempty"`
}

// NewSparseHost returns a SparseHost with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseHost() *SparseHost {
	this := SparseHost{}
	return &this
}

// GetHostName returns the HostName field value if set, zero value otherwise.
func (o *SparseHost) GetHostName() string {
	if o == nil || isNil(o.HostName) {
		var ret string
		return ret
	}
	return *o.HostName
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseHost) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseHost) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetAddresses returns the Addresses field value if set, zero value otherwise.
func (o *SparseHost) GetAddresses() []HostAddress {
	if o == nil || isNil(o.Addresses) {
		var ret []HostAddress
		return ret
	}
	return o.Addresses
}

func (o SparseHost) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseHost) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.HostName) {
		toSerialize["hostName"] = o.HostName
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Addresses) {
		toSerialize["addresses"] = o.Addresses
	}
	return toSerialize, nil
}
