// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ValidationDetails The request is syntactically valid but does not meet specific validation rules.
type ValidationDetails struct {
	SrsDetails
}

type _ValidationDetails ValidationDetails

// NewValidationDetails returns a ValidationDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewValidationDetails(type_ string, message string) *ValidationDetails {
	this := ValidationDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o ValidationDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ValidationDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	return toSerialize, nil
}

func (o *ValidationDetails) UnmarshalJSON(data []byte) (err error) {
	// _ValidationDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ValidationDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	return nil
}

// ValidationError is the error a call returns when the api answers with an error of type
// ValidationError, on whatever status. Find it with errors.As; Model() is the body as a
// *ValidationDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ValidationError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ValidationError struct {
	*APIError
	model *ValidationDetails
}

// Model returns the error's body as the ValidationDetails it is.
func (e *ValidationError) Model() *ValidationDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ValidationError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ValidationDetails as a *ValidationError.
func (o *ValidationDetails) rtrAPIError(failure *APIError) error {
	return &ValidationError{APIError: failure, model: o}
}
