// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseRegistry A registry provider
//
// The shape a `fields` selection answers with: Registry with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Registry and its guarantees back.
type SparseRegistry struct {
	// The name of the provider
	Name *string `json:"name,omitempty"`
	// The provider type
	ProviderType *ProviderType `json:"providerType,omitempty"`
	// In case of "REGISTRY" type the list of supported top level domains
	Tlds []TLD `json:"tlds,omitempty"`
}

// NewSparseRegistry returns a SparseRegistry with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseRegistry() *SparseRegistry {
	this := SparseRegistry{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseRegistry) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetProviderType returns the ProviderType field value if set, zero value otherwise.
func (o *SparseRegistry) GetProviderType() ProviderType {
	if o == nil || isNil(o.ProviderType) {
		var ret ProviderType
		return ret
	}
	return *o.ProviderType
}

// GetTlds returns the Tlds field value if set, zero value otherwise.
func (o *SparseRegistry) GetTlds() []TLD {
	if o == nil || isNil(o.Tlds) {
		var ret []TLD
		return ret
	}
	return o.Tlds
}

func (o SparseRegistry) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseRegistry) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.ProviderType) {
		toSerialize["providerType"] = o.ProviderType
	}
	if !isNil(o.Tlds) {
		toSerialize["tlds"] = o.Tlds
	}
	return toSerialize, nil
}
