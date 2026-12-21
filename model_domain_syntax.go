// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainSyntax Syntax restrictions on the domain name
type DomainSyntax struct {
	// The minimum length of the domain name
	MinLength int32 `json:"minLength"`
	// The maximum length of the domain name
	MaxLength int32 `json:"maxLength"`
	// The IDN standard the TLD applies
	IDNType *IDNType `json:"idnType,omitempty"`
	// The characters allowed in the domain name
	AllowedCharacters *string `json:"allowedCharacters,omitempty"`
	// The language codes supported by the TLD, keyed by language code
	LanguageCodes map[string]LanguageCode `json:"languageCodes,omitempty"`
	// Whether the TLD supports internationalized domain names
	IDNSupport bool `json:"idnSupport"`
}

type _DomainSyntax DomainSyntax

// NewDomainSyntax returns a DomainSyntax with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainSyntax(minLength int32, maxLength int32, idnSupport bool) *DomainSyntax {
	this := DomainSyntax{}
	this.MinLength = minLength
	this.MaxLength = maxLength
	this.IDNSupport = idnSupport
	return &this
}

// GetMinLength returns the MinLength field value
func (o *DomainSyntax) GetMinLength() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.MinLength
}

// GetMaxLength returns the MaxLength field value
func (o *DomainSyntax) GetMaxLength() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.MaxLength
}

// GetIDNType returns the IDNType field value if set, zero value otherwise.
func (o *DomainSyntax) GetIDNType() IDNType {
	if o == nil || isNil(o.IDNType) {
		var ret IDNType
		return ret
	}
	return *o.IDNType
}

// GetAllowedCharacters returns the AllowedCharacters field value if set, zero value otherwise.
func (o *DomainSyntax) GetAllowedCharacters() string {
	if o == nil || isNil(o.AllowedCharacters) {
		var ret string
		return ret
	}
	return *o.AllowedCharacters
}

// GetLanguageCodes returns the LanguageCodes field value if set, zero value otherwise.
func (o *DomainSyntax) GetLanguageCodes() map[string]LanguageCode {
	if o == nil || isNil(o.LanguageCodes) {
		var ret map[string]LanguageCode
		return ret
	}
	return o.LanguageCodes
}

// GetIDNSupport returns the IDNSupport field value
func (o *DomainSyntax) GetIDNSupport() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.IDNSupport
}

func (o DomainSyntax) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainSyntax) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["minLength"] = o.MinLength
	toSerialize["maxLength"] = o.MaxLength
	if !isNil(o.IDNType) {
		toSerialize["idnType"] = o.IDNType
	}
	if !isNil(o.AllowedCharacters) {
		toSerialize["allowedCharacters"] = o.AllowedCharacters
	}
	if !isNil(o.LanguageCodes) {
		toSerialize["languageCodes"] = o.LanguageCodes
	}
	toSerialize["idnSupport"] = o.IDNSupport
	return toSerialize, nil
}

func (o *DomainSyntax) UnmarshalJSON(data []byte) (err error) {
	varDomainSyntax := _DomainSyntax{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainSyntax)

	if err != nil {
		return err
	}

	*o = DomainSyntax(varDomainSyntax)

	return err
}
