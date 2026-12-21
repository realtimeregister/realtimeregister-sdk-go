// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ProcessStatusProhibitsResume The status of the process does not allow it to be resumed.
type ProcessStatusProhibitsResume struct {
	SrsDetails
}

type _ProcessStatusProhibitsResume ProcessStatusProhibitsResume

// NewProcessStatusProhibitsResume returns a ProcessStatusProhibitsResume with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProcessStatusProhibitsResume(type_ string, message string) *ProcessStatusProhibitsResume {
	this := ProcessStatusProhibitsResume{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o ProcessStatusProhibitsResume) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProcessStatusProhibitsResume) toMap() (map[string]interface{}, error) {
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

func (o *ProcessStatusProhibitsResume) UnmarshalJSON(data []byte) (err error) {
	// _ProcessStatusProhibitsResume embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ProcessStatusProhibitsResume{}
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

// ProcessStatusProhibitsResumeError is the error a call returns when the api answers with an error of type
// ProcessStatusProhibitsResume, on whatever status. Find it with errors.As; Model() is the body as a
// *ProcessStatusProhibitsResume. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ProcessStatusProhibitsResumeError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ProcessStatusProhibitsResumeError struct {
	*APIError
	model *ProcessStatusProhibitsResume
}

// Model returns the error's body as the ProcessStatusProhibitsResume it is.
func (e *ProcessStatusProhibitsResumeError) Model() *ProcessStatusProhibitsResume {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ProcessStatusProhibitsResumeError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ProcessStatusProhibitsResume as a *ProcessStatusProhibitsResumeError.
func (o *ProcessStatusProhibitsResume) rtrAPIError(failure *APIError) error {
	return &ProcessStatusProhibitsResumeError{APIError: failure, model: o}
}
