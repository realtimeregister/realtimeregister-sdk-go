// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// HostInfo A host as known at the registry
type HostInfo struct {
	// The host name
	HostName string `json:"hostName"`
	// The IP addresses of the host
	Addresses []HostAddressInfo `json:"addresses,omitempty"`
	// The date the host was created, when the registry returns it
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the host was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The status of the host
	Status []HostStatus `json:"status,omitempty"`
	// The superordinate domain of the host
	SuperordinateDomain *string `json:"superordinateDomain,omitempty"`
}

type _HostInfo HostInfo

// NewHostInfo returns a HostInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostInfo(hostName string) *HostInfo {
	this := HostInfo{}
	this.HostName = hostName
	return &this
}

// GetHostName returns the HostName field value
func (o *HostInfo) GetHostName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HostName
}

// GetAddresses returns the Addresses field value if set, zero value otherwise.
func (o *HostInfo) GetAddresses() []HostAddressInfo {
	if o == nil || isNil(o.Addresses) {
		var ret []HostAddressInfo
		return ret
	}
	return o.Addresses
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *HostInfo) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *HostInfo) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *HostInfo) GetStatus() []HostStatus {
	if o == nil || isNil(o.Status) {
		var ret []HostStatus
		return ret
	}
	return o.Status
}

// GetSuperordinateDomain returns the SuperordinateDomain field value if set, zero value otherwise.
func (o *HostInfo) GetSuperordinateDomain() string {
	if o == nil || isNil(o.SuperordinateDomain) {
		var ret string
		return ret
	}
	return *o.SuperordinateDomain
}

func (o HostInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["hostName"] = o.HostName
	if !isNil(o.Addresses) {
		toSerialize["addresses"] = o.Addresses
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.SuperordinateDomain) {
		toSerialize["superordinateDomain"] = o.SuperordinateDomain
	}
	return toSerialize, nil
}

func (o *HostInfo) UnmarshalJSON(data []byte) (err error) {
	varHostInfo := _HostInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varHostInfo)

	if err != nil {
		return err
	}

	*o = HostInfo(varHostInfo)

	return err
}
