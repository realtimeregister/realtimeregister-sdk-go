// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// AuthcodeInvalidDetails The authorization code is invalid.
type AuthcodeInvalidDetails struct {
	SrsDetails
}

type _AuthcodeInvalidDetails AuthcodeInvalidDetails

// NewAuthcodeInvalidDetails returns a AuthcodeInvalidDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAuthcodeInvalidDetails(type_ string, message string) *AuthcodeInvalidDetails {
	this := AuthcodeInvalidDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o AuthcodeInvalidDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AuthcodeInvalidDetails) toMap() (map[string]interface{}, error) {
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

func (o *AuthcodeInvalidDetails) UnmarshalJSON(data []byte) (err error) {
	// _AuthcodeInvalidDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = AuthcodeInvalidDetails{}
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

// AuthcodeInvalidError is the error a call returns when the api answers with an error of type
// AuthcodeInvalidError, on whatever status. Find it with errors.As; Model() is the body as a
// *AuthcodeInvalidDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *AuthcodeInvalidError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type AuthcodeInvalidError struct {
	*APIError
	model *AuthcodeInvalidDetails
}

// Model returns the error's body as the AuthcodeInvalidDetails it is.
func (e *AuthcodeInvalidError) Model() *AuthcodeInvalidDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *AuthcodeInvalidError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this AuthcodeInvalidDetails as a *AuthcodeInvalidError.
func (o *AuthcodeInvalidDetails) rtrAPIError(failure *APIError) error {
	return &AuthcodeInvalidError{APIError: failure, model: o}
}
