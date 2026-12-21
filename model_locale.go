// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// Locale A locale that can be used in brand templates
type Locale struct {
	// The language code
	Code string `json:"code"`
	// The display name
	Name string `json:"name"`
}

type _Locale Locale

// NewLocale returns a Locale with the properties the api requires, and no
// other: a property left unset is not sent.
func NewLocale(code string, name string) *Locale {
	this := Locale{}
	this.Code = code
	this.Name = name
	return &this
}

// GetCode returns the Code field value
func (o *Locale) GetCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Code
}

// GetName returns the Name field value
func (o *Locale) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

func (o Locale) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Locale) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["code"] = o.Code
	toSerialize["name"] = o.Name
	return toSerialize, nil
}

func (o *Locale) UnmarshalJSON(data []byte) (err error) {
	varLocale := _Locale{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varLocale)

	if err != nil {
		return err
	}

	*o = Locale(varLocale)

	return err
}
