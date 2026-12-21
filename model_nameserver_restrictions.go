// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// NameserverRestrictions Restrictions on the amount of entries
type NameserverRestrictions struct {
	// Minimum amount of entries to be supplied
	Min int32 `json:"min"`
	// Maximum amount of entries to be supplied
	Max int32 `json:"max"`
	// It is possible that a value is not required but there is a minimum specified, this means that if a value is supplied it should have at least the minimum amount
	Required bool `json:"required"`
}

type _NameserverRestrictions NameserverRestrictions

// NewNameserverRestrictions returns a NameserverRestrictions with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNameserverRestrictions(min int32, max int32, required bool) *NameserverRestrictions {
	this := NameserverRestrictions{}
	this.Min = min
	this.Max = max
	this.Required = required
	return &this
}

// GetMin returns the Min field value
func (o *NameserverRestrictions) GetMin() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Min
}

// GetMax returns the Max field value
func (o *NameserverRestrictions) GetMax() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Max
}

// GetRequired returns the Required field value
func (o *NameserverRestrictions) GetRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Required
}

func (o NameserverRestrictions) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NameserverRestrictions) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["min"] = o.Min
	toSerialize["max"] = o.Max
	toSerialize["required"] = o.Required
	return toSerialize, nil
}

func (o *NameserverRestrictions) UnmarshalJSON(data []byte) (err error) {
	varNameserverRestrictions := _NameserverRestrictions{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varNameserverRestrictions)

	if err != nil {
		return err
	}

	*o = NameserverRestrictions(varNameserverRestrictions)

	return err
}
