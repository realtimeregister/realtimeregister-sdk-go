// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// KeyDataInfo DNSSEC key data as known at the registry
type KeyDataInfo struct {
	// The DNSSEC flags
	Flags *int32 `json:"flags,omitempty"`
	// The DNSSEC protocol
	Protocol *int32 `json:"protocol,omitempty"`
	// The DNSSEC algorithm
	Algorithm *int32 `json:"algorithm,omitempty"`
	// The base64 encoded public key
	PublicKey *string `json:"publicKey,omitempty"`
	// The DS data record corresponding to this key
	DSData *DSDataInfo `json:"dsData,omitempty"`
}

// NewKeyDataInfo returns a KeyDataInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewKeyDataInfo() *KeyDataInfo {
	this := KeyDataInfo{}
	return &this
}

// GetFlags returns the Flags field value if set, zero value otherwise.
func (o *KeyDataInfo) GetFlags() int32 {
	if o == nil || isNil(o.Flags) {
		var ret int32
		return ret
	}
	return *o.Flags
}

// GetProtocol returns the Protocol field value if set, zero value otherwise.
func (o *KeyDataInfo) GetProtocol() int32 {
	if o == nil || isNil(o.Protocol) {
		var ret int32
		return ret
	}
	return *o.Protocol
}

// GetAlgorithm returns the Algorithm field value if set, zero value otherwise.
func (o *KeyDataInfo) GetAlgorithm() int32 {
	if o == nil || isNil(o.Algorithm) {
		var ret int32
		return ret
	}
	return *o.Algorithm
}

// GetPublicKey returns the PublicKey field value if set, zero value otherwise.
func (o *KeyDataInfo) GetPublicKey() string {
	if o == nil || isNil(o.PublicKey) {
		var ret string
		return ret
	}
	return *o.PublicKey
}

// GetDSData returns the DSData field value if set, zero value otherwise.
func (o *KeyDataInfo) GetDSData() DSDataInfo {
	if o == nil || isNil(o.DSData) {
		var ret DSDataInfo
		return ret
	}
	return *o.DSData
}

func (o KeyDataInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o KeyDataInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Flags) {
		toSerialize["flags"] = o.Flags
	}
	if !isNil(o.Protocol) {
		toSerialize["protocol"] = o.Protocol
	}
	if !isNil(o.Algorithm) {
		toSerialize["algorithm"] = o.Algorithm
	}
	if !isNil(o.PublicKey) {
		toSerialize["publicKey"] = o.PublicKey
	}
	if !isNil(o.DSData) {
		toSerialize["dsData"] = o.DSData
	}
	return toSerialize, nil
}
