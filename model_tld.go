// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// TLD A top level domain
type TLD struct {
	// The TLD
	Name string `json:"name"`
}

type _Tld TLD

// NewTLD returns a TLD with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTLD(name string) *TLD {
	this := TLD{}
	this.Name = name
	return &this
}

// GetName returns the Name field value
func (o *TLD) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

func (o TLD) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TLD) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	return toSerialize, nil
}

func (o *TLD) UnmarshalJSON(data []byte) (err error) {
	varTld := _Tld{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varTld)

	if err != nil {
		return err
	}

	*o = TLD(varTld)

	return err
}
