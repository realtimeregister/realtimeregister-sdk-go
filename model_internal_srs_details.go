// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// InternalSRSDetails A generic internal error occurred. Contact support when you encounter it.
type InternalSRSDetails struct {
	SrsDetails
}

type _InternalSRSDetails InternalSRSDetails

// NewInternalSRSDetails returns a InternalSRSDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInternalSRSDetails(type_ string, message string) *InternalSRSDetails {
	this := InternalSRSDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o InternalSRSDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InternalSRSDetails) toMap() (map[string]interface{}, error) {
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

func (o *InternalSRSDetails) UnmarshalJSON(data []byte) (err error) {
	// _InternalSRSDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InternalSRSDetails{}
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

// InternalSRSError is the error a call returns when the api answers with an error of type
// InternalSRSError, on whatever status. Find it with errors.As; Model() is the body as a
// *InternalSRSDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *InternalSRSError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type InternalSRSError struct {
	*APIError
	model *InternalSRSDetails
}

// Model returns the error's body as the InternalSRSDetails it is.
func (e *InternalSRSError) Model() *InternalSRSDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *InternalSRSError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this InternalSRSDetails as a *InternalSRSError.
func (o *InternalSRSDetails) rtrAPIError(failure *APIError) error {
	return &InternalSRSError{APIError: failure, model: o}
}
