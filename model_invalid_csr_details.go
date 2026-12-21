// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// InvalidCSRDetails The certificate signing request is invalid.
type InvalidCSRDetails struct {
	SrsDetails
}

type _InvalidCSRDetails InvalidCSRDetails

// NewInvalidCSRDetails returns a InvalidCSRDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInvalidCSRDetails(type_ string, message string) *InvalidCSRDetails {
	this := InvalidCSRDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o InvalidCSRDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InvalidCSRDetails) toMap() (map[string]interface{}, error) {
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

func (o *InvalidCSRDetails) UnmarshalJSON(data []byte) (err error) {
	// _InvalidCSRDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InvalidCSRDetails{}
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

// InvalidCSRError is the error a call returns when the api answers with an error of type
// InvalidCSRException, on whatever status. Find it with errors.As; Model() is the body as a
// *InvalidCSRDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *InvalidCSRError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type InvalidCSRError struct {
	*APIError
	model *InvalidCSRDetails
}

// Model returns the error's body as the InvalidCSRDetails it is.
func (e *InvalidCSRError) Model() *InvalidCSRDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *InvalidCSRError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this InvalidCSRDetails as a *InvalidCSRError.
func (o *InvalidCSRDetails) rtrAPIError(failure *APIError) error {
	return &InvalidCSRError{APIError: failure, model: o}
}
