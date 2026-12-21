// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// HostAddressInfo An IP address of a host at the registry
type HostAddressInfo struct {
	// The IP version of the address
	IPVersion *IPVersion `json:"ipVersion,omitempty"`
	// The IP address
	Address *string `json:"address,omitempty"`
}

// NewHostAddressInfo returns a HostAddressInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostAddressInfo() *HostAddressInfo {
	this := HostAddressInfo{}
	return &this
}

// GetIPVersion returns the IPVersion field value if set, zero value otherwise.
func (o *HostAddressInfo) GetIPVersion() IPVersion {
	if o == nil || isNil(o.IPVersion) {
		var ret IPVersion
		return ret
	}
	return *o.IPVersion
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *HostAddressInfo) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

func (o HostAddressInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostAddressInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.IPVersion) {
		toSerialize["ipVersion"] = o.IPVersion
	}
	if !isNil(o.Address) {
		toSerialize["address"] = o.Address
	}
	return toSerialize, nil
}
