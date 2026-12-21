// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainCommandKeyData is a model of the api.
type DomainCommandKeyData struct {
	Flags     int32  `json:"flags"`
	Protocol  int32  `json:"protocol"`
	Algorithm int32  `json:"algorithm"`
	PublicKey string `json:"publicKey"`
}

type _DomainCommandKeyData DomainCommandKeyData

// NewDomainCommandKeyData returns a DomainCommandKeyData with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainCommandKeyData(flags int32, protocol int32, algorithm int32, publicKey string) *DomainCommandKeyData {
	this := DomainCommandKeyData{}
	this.Flags = flags
	this.Protocol = protocol
	this.Algorithm = algorithm
	this.PublicKey = publicKey
	return &this
}

// GetFlags returns the Flags field value
func (o *DomainCommandKeyData) GetFlags() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Flags
}

// GetProtocol returns the Protocol field value
func (o *DomainCommandKeyData) GetProtocol() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Protocol
}

// GetAlgorithm returns the Algorithm field value
func (o *DomainCommandKeyData) GetAlgorithm() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Algorithm
}

// GetPublicKey returns the PublicKey field value
func (o *DomainCommandKeyData) GetPublicKey() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PublicKey
}

func (o DomainCommandKeyData) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainCommandKeyData) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["flags"] = o.Flags
	toSerialize["protocol"] = o.Protocol
	toSerialize["algorithm"] = o.Algorithm
	toSerialize["publicKey"] = o.PublicKey
	return toSerialize, nil
}

func (o *DomainCommandKeyData) UnmarshalJSON(data []byte) (err error) {
	varDomainCommandKeyData := _DomainCommandKeyData{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainCommandKeyData)

	if err != nil {
		return err
	}

	*o = DomainCommandKeyData(varDomainCommandKeyData)

	return err
}
