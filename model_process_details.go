// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ProcessDetails The API encountered an unrecoverable error while executing the request.
type ProcessDetails struct {
	SrsDetails
}

type _ProcessDetails ProcessDetails

// NewProcessDetails returns a ProcessDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProcessDetails(type_ string, message string) *ProcessDetails {
	this := ProcessDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o ProcessDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProcessDetails) toMap() (map[string]interface{}, error) {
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

func (o *ProcessDetails) UnmarshalJSON(data []byte) (err error) {
	// _ProcessDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ProcessDetails{}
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

// ProcessError is the error a call returns when the api answers with an error of type
// ProcessError, on whatever status. Find it with errors.As; Model() is the body as a
// *ProcessDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ProcessError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ProcessError struct {
	*APIError
	model *ProcessDetails
}

// Model returns the error's body as the ProcessDetails it is.
func (e *ProcessError) Model() *ProcessDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ProcessError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ProcessDetails as a *ProcessError.
func (o *ProcessDetails) rtrAPIError(failure *APIError) error {
	return &ProcessError{APIError: failure, model: o}
}
