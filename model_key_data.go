// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// KeyData DNSSEC key data.
type KeyData struct {
	// The DNSSEC flags:
	//   * `256` - Zone Signing Key (ZSK)
	//   * `257` - Key Signing Key (KSK)
	Flags int32 `json:"flags"`
	// The DNSSEC protocol:
	//   * `3` - Next Secure v3 (NSEC3)
	// The api's default is 3: the client does not send it for you.
	Protocol int32 `json:"protocol"`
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
	// The base64 encoded public key
	PublicKey string `json:"publicKey"`
}

type _KeyData KeyData

// NewKeyData returns a KeyData with the properties the api requires, and no
// other: a property left unset is not sent.
func NewKeyData(flags int32, protocol int32, algorithm int32, publicKey string) *KeyData {
	this := KeyData{}
	this.Flags = flags
	this.Protocol = protocol
	this.Algorithm = algorithm
	this.PublicKey = publicKey
	return &this
}

// GetFlags returns the Flags field value
func (o *KeyData) GetFlags() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Flags
}

// SetFlags sets field value
func (o *KeyData) SetFlags(v int32) {
	o.Flags = v
}

// GetProtocol returns the Protocol field value
func (o *KeyData) GetProtocol() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Protocol
}

// SetProtocol sets field value
func (o *KeyData) SetProtocol(v int32) {
	o.Protocol = v
}

// GetAlgorithm returns the Algorithm field value
func (o *KeyData) GetAlgorithm() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Algorithm
}

// SetAlgorithm sets field value
func (o *KeyData) SetAlgorithm(v int32) {
	o.Algorithm = v
}

// GetPublicKey returns the PublicKey field value
func (o *KeyData) GetPublicKey() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PublicKey
}

// SetPublicKey sets field value
func (o *KeyData) SetPublicKey(v string) {
	o.PublicKey = v
}

func (o KeyData) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o KeyData) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["flags"] = o.Flags
	toSerialize["protocol"] = o.Protocol
	toSerialize["algorithm"] = o.Algorithm
	toSerialize["publicKey"] = o.PublicKey
	return toSerialize, nil
}

func (o *KeyData) UnmarshalJSON(data []byte) (err error) {
	varKeyData := _KeyData{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varKeyData)

	if err != nil {
		return err
	}

	*o = KeyData(varKeyData)

	return err
}
