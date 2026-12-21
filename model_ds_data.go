// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DSData DNSSEC delegation signer (DS) data.
type DSData struct {
	// DNSSEC key tag
	KeyTag int32 `json:"keyTag"`
	// The DNSSEC algorithm
	//   * `3` - DSA/SHA1
	//   * `5` - RSA/SHA-1
	//   * `6` - DSA-NSEC3-SHA1
	//   * `7` - RSASHA1-NSEC3-SHA1
	//   * `8` - RSA/SHA-256
	//   * `10` - RSA/SHA-512
	//   * `12` - GOST R 34.10-2001
	//   * `13` - ECDSA Curve P-256 with SHA-256
	//   * `14` - ECDSA Curve P-384 with SHA-384
	//   * `15` - Ed25519
	//   * `16` - Ed448
	//   * `17` - SM2 signing algorithm with SM3 hashing algorithm
	//   * `23` - GOST R 34.10.2012
	Algorithm int32 `json:"algorithm"`
	// The DNSSEC digest type
	//   * `1` - SHA-1
	//   * `2` - SHA-256
	//   * `3` - GOST R 34.11-94
	//   * `4` - SHA-384
	DigestType int32 `json:"digestType"`
	// DNSSEC digest
	Digest string `json:"digest"`
}

type _DsData DSData

// NewDSData returns a DSData with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDSData(keyTag int32, algorithm int32, digestType int32, digest string) *DSData {
	this := DSData{}
	this.KeyTag = keyTag
	this.Algorithm = algorithm
	this.DigestType = digestType
	this.Digest = digest
	return &this
}

// GetKeyTag returns the KeyTag field value
func (o *DSData) GetKeyTag() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.KeyTag
}

// SetKeyTag sets field value
func (o *DSData) SetKeyTag(v int32) {
	o.KeyTag = v
}

// GetAlgorithm returns the Algorithm field value
func (o *DSData) GetAlgorithm() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Algorithm
}

// SetAlgorithm sets field value
func (o *DSData) SetAlgorithm(v int32) {
	o.Algorithm = v
}

// GetDigestType returns the DigestType field value
func (o *DSData) GetDigestType() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.DigestType
}

// SetDigestType sets field value
func (o *DSData) SetDigestType(v int32) {
	o.DigestType = v
}

// GetDigest returns the Digest field value
func (o *DSData) GetDigest() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Digest
}

// SetDigest sets field value
func (o *DSData) SetDigest(v string) {
	o.Digest = v
}

func (o DSData) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DSData) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["keyTag"] = o.KeyTag
	toSerialize["algorithm"] = o.Algorithm
	toSerialize["digestType"] = o.DigestType
	toSerialize["digest"] = o.Digest
	return toSerialize, nil
}

func (o *DSData) UnmarshalJSON(data []byte) (err error) {
	varDsData := _DsData{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDsData)

	if err != nil {
		return err
	}

	*o = DSData(varDsData)

	return err
}
