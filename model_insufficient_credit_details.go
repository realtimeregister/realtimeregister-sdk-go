// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// InsufficientCreditDetails Insufficient credit is available for the action.
type InsufficientCreditDetails struct {
	SrsDetails
}

type _InsufficientCreditDetails InsufficientCreditDetails

// NewInsufficientCreditDetails returns a InsufficientCreditDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInsufficientCreditDetails(type_ string, message string) *InsufficientCreditDetails {
	this := InsufficientCreditDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o InsufficientCreditDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InsufficientCreditDetails) toMap() (map[string]interface{}, error) {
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

func (o *InsufficientCreditDetails) UnmarshalJSON(data []byte) (err error) {
	// _InsufficientCreditDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InsufficientCreditDetails{}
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

// InsufficientCreditError is the error a call returns when the api answers with an error of type
// InsufficientCreditException, on whatever status. Find it with errors.As; Model() is the body as a
// *InsufficientCreditDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *InsufficientCreditError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type InsufficientCreditError struct {
	*APIError
	model *InsufficientCreditDetails
}

// Model returns the error's body as the InsufficientCreditDetails it is.
func (e *InsufficientCreditError) Model() *InsufficientCreditDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *InsufficientCreditError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this InsufficientCreditDetails as a *InsufficientCreditError.
func (o *InsufficientCreditDetails) rtrAPIError(failure *APIError) error {
	return &InsufficientCreditError{APIError: failure, model: o}
}
