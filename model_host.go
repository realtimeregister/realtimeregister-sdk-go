// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Host A host (name server).
type Host struct {
	// The host name
	HostName string `json:"hostName"`
	// The date the host was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the host was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The IP addresses of the host, absent when it has none
	Addresses []HostAddress `json:"addresses,omitempty"`
}

type _Host Host

// NewHost returns a Host with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHost(hostName string, createdDate time.Time) *Host {
	this := Host{}
	this.HostName = hostName
	this.CreatedDate = createdDate
	return &this
}

// GetHostName returns the HostName field value
func (o *Host) GetHostName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HostName
}

// GetCreatedDate returns the CreatedDate field value
func (o *Host) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Host) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetAddresses returns the Addresses field value if set, zero value otherwise.
func (o *Host) GetAddresses() []HostAddress {
	if o == nil || isNil(o.Addresses) {
		var ret []HostAddress
		return ret
	}
	return o.Addresses
}

func (o Host) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Host) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["hostName"] = o.HostName
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Addresses) {
		toSerialize["addresses"] = o.Addresses
	}
	return toSerialize, nil
}

func (o *Host) UnmarshalJSON(data []byte) (err error) {
	varHost := _Host{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varHost)

	if err != nil {
		return err
	}

	*o = Host(varHost)

	return err
}
