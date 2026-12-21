// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// TLDInfo TLD metadata
type TLDInfo struct {
	// The metadata for the TLD
	Metadata TLDMetadata `json:"metadata"`
	// The provider which offers this tld
	Provider string `json:"provider"`
	// Domain extensions which have the same metadata, may contain multiple levels (e.g. "es" and "com.es")
	ApplicableFor []string `json:"applicableFor"`
}

type _TldInfo TLDInfo

// NewTLDInfo returns a TLDInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTLDInfo(metadata TLDMetadata, provider string, applicableFor []string) *TLDInfo {
	this := TLDInfo{}
	this.Metadata = metadata
	this.Provider = provider
	this.ApplicableFor = applicableFor
	return &this
}

// GetMetadata returns the Metadata field value
func (o *TLDInfo) GetMetadata() TLDMetadata {
	if o == nil {
		var ret TLDMetadata
		return ret
	}

	return o.Metadata
}

// GetProvider returns the Provider field value
func (o *TLDInfo) GetProvider() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Provider
}

// GetApplicableFor returns the ApplicableFor field value
func (o *TLDInfo) GetApplicableFor() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.ApplicableFor
}

func (o TLDInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TLDInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["metadata"] = o.Metadata
	toSerialize["provider"] = o.Provider
	toSerialize["applicableFor"] = o.ApplicableFor
	return toSerialize, nil
}

func (o *TLDInfo) UnmarshalJSON(data []byte) (err error) {
	varTldInfo := _TldInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varTldInfo)

	if err != nil {
		return err
	}

	*o = TLDInfo(varTldInfo)

	return err
}
