// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// LanguageCode A language code supported by the TLD
type LanguageCode struct {
	// The name of the language
	Name string `json:"name"`
	// The characters allowed for this language
	AllowedCharacters *string `json:"allowedCharacters,omitempty"`
}

type _LanguageCode LanguageCode

// NewLanguageCode returns a LanguageCode with the properties the api requires, and no
// other: a property left unset is not sent.
func NewLanguageCode(name string) *LanguageCode {
	this := LanguageCode{}
	this.Name = name
	return &this
}

// GetName returns the Name field value
func (o *LanguageCode) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetAllowedCharacters returns the AllowedCharacters field value if set, zero value otherwise.
func (o *LanguageCode) GetAllowedCharacters() string {
	if o == nil || isNil(o.AllowedCharacters) {
		var ret string
		return ret
	}
	return *o.AllowedCharacters
}

func (o LanguageCode) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o LanguageCode) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	if !isNil(o.AllowedCharacters) {
		toSerialize["allowedCharacters"] = o.AllowedCharacters
	}
	return toSerialize, nil
}

func (o *LanguageCode) UnmarshalJSON(data []byte) (err error) {
	varLanguageCode := _LanguageCode{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varLanguageCode)

	if err != nil {
		return err
	}

	*o = LanguageCode(varLanguageCode)

	return err
}
