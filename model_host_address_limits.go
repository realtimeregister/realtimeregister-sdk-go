// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// HostAddressLimits Restrictions on the amount of entries
type HostAddressLimits struct {
	// Minimum amount of entries to be supplied
	Min int32 `json:"min"`
	// Maximum amount of entries to be supplied
	Max int32 `json:"max"`
}

type _HostAddressLimits HostAddressLimits

// NewHostAddressLimits returns a HostAddressLimits with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostAddressLimits(min int32, max int32) *HostAddressLimits {
	this := HostAddressLimits{}
	this.Min = min
	this.Max = max
	return &this
}

// GetMin returns the Min field value
func (o *HostAddressLimits) GetMin() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Min
}

// GetMax returns the Max field value
func (o *HostAddressLimits) GetMax() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Max
}

func (o HostAddressLimits) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostAddressLimits) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["min"] = o.Min
	toSerialize["max"] = o.Max
	return toSerialize, nil
}

func (o *HostAddressLimits) UnmarshalJSON(data []byte) (err error) {
	varHostAddressLimits := _HostAddressLimits{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varHostAddressLimits)

	if err != nil {
		return err
	}

	*o = HostAddressLimits(varHostAddressLimits)

	return err
}
