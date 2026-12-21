// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Registry A registry provider
type Registry struct {
	// The name of the provider
	Name string `json:"name"`
	// The provider type
	ProviderType ProviderType `json:"providerType"`
	// In case of "REGISTRY" type the list of supported top level domains
	Tlds []TLD `json:"tlds,omitempty"`
}

type _Registry Registry

// NewRegistry returns a Registry with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRegistry(name string, providerType ProviderType) *Registry {
	this := Registry{}
	this.Name = name
	this.ProviderType = providerType
	return &this
}

// GetName returns the Name field value
func (o *Registry) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetProviderType returns the ProviderType field value
func (o *Registry) GetProviderType() ProviderType {
	if o == nil {
		var ret ProviderType
		return ret
	}

	return o.ProviderType
}

// GetTlds returns the Tlds field value if set, zero value otherwise.
func (o *Registry) GetTlds() []TLD {
	if o == nil || isNil(o.Tlds) {
		var ret []TLD
		return ret
	}
	return o.Tlds
}

func (o Registry) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Registry) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["providerType"] = o.ProviderType
	if !isNil(o.Tlds) {
		toSerialize["tlds"] = o.Tlds
	}
	return toSerialize, nil
}

func (o *Registry) UnmarshalJSON(data []byte) (err error) {
	varRegistry := _Registry{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRegistry)

	if err != nil {
		return err
	}

	*o = Registry(varRegistry)

	return err
}
