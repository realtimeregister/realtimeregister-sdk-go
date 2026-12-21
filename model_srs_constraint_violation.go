// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SrsConstraintViolation A single constraint violation within a validation error.
type SrsConstraintViolation struct {
	// The violation message
	Message string `json:"message"`
	// The field with a violation
	Field string `json:"field"`
	// The value of the field with a violation
	Value interface{} `json:"value,omitempty"`
}

type _SrsConstraintViolation SrsConstraintViolation

// NewSrsConstraintViolation returns a SrsConstraintViolation with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSrsConstraintViolation(message string, field string) *SrsConstraintViolation {
	this := SrsConstraintViolation{}
	this.Message = message
	this.Field = field
	return &this
}

// GetMessage returns the Message field value
func (o *SrsConstraintViolation) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Message
}

// GetField returns the Field field value
func (o *SrsConstraintViolation) GetField() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Field
}

// GetValue returns the Value field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SrsConstraintViolation) GetValue() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Value
}

func (o SrsConstraintViolation) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SrsConstraintViolation) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["message"] = o.Message
	toSerialize["field"] = o.Field
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}
	return toSerialize, nil
}

func (o *SrsConstraintViolation) UnmarshalJSON(data []byte) (err error) {
	varSrsConstraintViolation := _SrsConstraintViolation{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSrsConstraintViolation)

	if err != nil {
		return err
	}

	*o = SrsConstraintViolation(varSrsConstraintViolation)

	return err
}
