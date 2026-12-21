// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// HostRestrictionsResponse is a model of the api.
type HostRestrictionsResponse struct {
	AddressesTotal *HostAddressLimits `json:"addressesTotal,omitempty"`
	AddressesIPv6  *HostAddressLimits `json:"addressesIPv6,omitempty"`
	AddressesIPv4  *HostAddressLimits `json:"addressesIPv4,omitempty"`
}

// NewHostRestrictionsResponse returns a HostRestrictionsResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostRestrictionsResponse() *HostRestrictionsResponse {
	this := HostRestrictionsResponse{}
	return &this
}

// GetAddressesTotal returns the AddressesTotal field value if set, zero value otherwise.
func (o *HostRestrictionsResponse) GetAddressesTotal() HostAddressLimits {
	if o == nil || isNil(o.AddressesTotal) {
		var ret HostAddressLimits
		return ret
	}
	return *o.AddressesTotal
}

// GetAddressesIPv6 returns the AddressesIPv6 field value if set, zero value otherwise.
func (o *HostRestrictionsResponse) GetAddressesIPv6() HostAddressLimits {
	if o == nil || isNil(o.AddressesIPv6) {
		var ret HostAddressLimits
		return ret
	}
	return *o.AddressesIPv6
}

// GetAddressesIPv4 returns the AddressesIPv4 field value if set, zero value otherwise.
func (o *HostRestrictionsResponse) GetAddressesIPv4() HostAddressLimits {
	if o == nil || isNil(o.AddressesIPv4) {
		var ret HostAddressLimits
		return ret
	}
	return *o.AddressesIPv4
}

func (o HostRestrictionsResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostRestrictionsResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.AddressesTotal) {
		toSerialize["addressesTotal"] = o.AddressesTotal
	}
	if !isNil(o.AddressesIPv6) {
		toSerialize["addressesIPv6"] = o.AddressesIPv6
	}
	if !isNil(o.AddressesIPv4) {
		toSerialize["addressesIPv4"] = o.AddressesIPv4
	}
	return toSerialize, nil
}
