// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// DSDataInfo DNSSEC DS data as known at the registry
type DSDataInfo struct {
	// DNSSEC key tag
	KeyTag *int32 `json:"keyTag,omitempty"`
	// The DNSSEC algorithm
	Algorithm *int32 `json:"algorithm,omitempty"`
	// The DNSSEC digest type
	DigestType *int32 `json:"digestType,omitempty"`
	// DNSSEC digest
	Digest *string `json:"digest,omitempty"`
}

// NewDSDataInfo returns a DSDataInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDSDataInfo() *DSDataInfo {
	this := DSDataInfo{}
	return &this
}

// GetKeyTag returns the KeyTag field value if set, zero value otherwise.
func (o *DSDataInfo) GetKeyTag() int32 {
	if o == nil || isNil(o.KeyTag) {
		var ret int32
		return ret
	}
	return *o.KeyTag
}

// GetAlgorithm returns the Algorithm field value if set, zero value otherwise.
func (o *DSDataInfo) GetAlgorithm() int32 {
	if o == nil || isNil(o.Algorithm) {
		var ret int32
		return ret
	}
	return *o.Algorithm
}

// GetDigestType returns the DigestType field value if set, zero value otherwise.
func (o *DSDataInfo) GetDigestType() int32 {
	if o == nil || isNil(o.DigestType) {
		var ret int32
		return ret
	}
	return *o.DigestType
}

// GetDigest returns the Digest field value if set, zero value otherwise.
func (o *DSDataInfo) GetDigest() string {
	if o == nil || isNil(o.Digest) {
		var ret string
		return ret
	}
	return *o.Digest
}

func (o DSDataInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DSDataInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.KeyTag) {
		toSerialize["keyTag"] = o.KeyTag
	}
	if !isNil(o.Algorithm) {
		toSerialize["algorithm"] = o.Algorithm
	}
	if !isNil(o.DigestType) {
		toSerialize["digestType"] = o.DigestType
	}
	if !isNil(o.Digest) {
		toSerialize["digest"] = o.Digest
	}
	return toSerialize, nil
}
