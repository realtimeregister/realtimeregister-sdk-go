// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainCommandDSData is a model of the api.
type DomainCommandDSData struct {
	KeyTag     int32  `json:"keyTag"`
	Algorithm  int32  `json:"algorithm"`
	DigestType int32  `json:"digestType"`
	Digest     string `json:"digest"`
}

type _DomainCommandDsData DomainCommandDSData

// NewDomainCommandDSData returns a DomainCommandDSData with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainCommandDSData(keyTag int32, algorithm int32, digestType int32, digest string) *DomainCommandDSData {
	this := DomainCommandDSData{}
	this.KeyTag = keyTag
	this.Algorithm = algorithm
	this.DigestType = digestType
	this.Digest = digest
	return &this
}

// GetKeyTag returns the KeyTag field value
func (o *DomainCommandDSData) GetKeyTag() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.KeyTag
}

// GetAlgorithm returns the Algorithm field value
func (o *DomainCommandDSData) GetAlgorithm() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Algorithm
}

// GetDigestType returns the DigestType field value
func (o *DomainCommandDSData) GetDigestType() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.DigestType
}

// GetDigest returns the Digest field value
func (o *DomainCommandDSData) GetDigest() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Digest
}

func (o DomainCommandDSData) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainCommandDSData) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["keyTag"] = o.KeyTag
	toSerialize["algorithm"] = o.Algorithm
	toSerialize["digestType"] = o.DigestType
	toSerialize["digest"] = o.Digest
	return toSerialize, nil
}

func (o *DomainCommandDSData) UnmarshalJSON(data []byte) (err error) {
	varDomainCommandDsData := _DomainCommandDsData{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainCommandDsData)

	if err != nil {
		return err
	}

	*o = DomainCommandDSData(varDomainCommandDsData)

	return err
}
