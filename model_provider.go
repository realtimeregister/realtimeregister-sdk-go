// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Provider A provider
type Provider struct {
	// The name of the provider
	Name string `json:"name"`
	// The provider type
	ProviderType ProviderType `json:"providerType"`
}

type _Provider Provider

// NewProvider returns a Provider with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProvider(name string, providerType ProviderType) *Provider {
	this := Provider{}
	this.Name = name
	this.ProviderType = providerType
	return &this
}

// GetName returns the Name field value
func (o *Provider) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetProviderType returns the ProviderType field value
func (o *Provider) GetProviderType() ProviderType {
	if o == nil {
		var ret ProviderType
		return ret
	}

	return o.ProviderType
}

func (o Provider) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Provider) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["providerType"] = o.ProviderType
	return toSerialize, nil
}

func (o *Provider) UnmarshalJSON(data []byte) (err error) {
	varProvider := _Provider{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProvider)

	if err != nil {
		return err
	}

	*o = Provider(varProvider)

	return err
}
