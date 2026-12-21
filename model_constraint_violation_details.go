// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ConstraintViolationDetails The request parameters did not meet validation. The violations list each field that failed.
type ConstraintViolationDetails struct {
	SrsDetails
	// List of constraint violations
	Violations []SrsConstraintViolation `json:"violations,omitempty"`
}

type _ConstraintViolationDetails ConstraintViolationDetails

// NewConstraintViolationDetails returns a ConstraintViolationDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewConstraintViolationDetails(type_ string, message string) *ConstraintViolationDetails {
	this := ConstraintViolationDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

// GetViolations returns the Violations field value if set, zero value otherwise.
func (o *ConstraintViolationDetails) GetViolations() []SrsConstraintViolation {
	if o == nil || isNil(o.Violations) {
		var ret []SrsConstraintViolation
		return ret
	}
	return o.Violations
}

func (o ConstraintViolationDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ConstraintViolationDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	if !isNil(o.Violations) {
		toSerialize["violations"] = o.Violations
	}
	return toSerialize, nil
}

func (o *ConstraintViolationDetails) UnmarshalJSON(data []byte) (err error) {
	// _ConstraintViolationDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ConstraintViolationDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		Violations []SrsConstraintViolation `json:"violations,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Violations = own.Violations
	return nil
}

// ConstraintViolationError is the error a call returns when the api answers with an error of type
// ConstraintViolationException, on whatever status. Find it with errors.As; Model() is the body as a
// *ConstraintViolationDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ConstraintViolationError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ConstraintViolationError struct {
	*APIError
	model *ConstraintViolationDetails
}

// Model returns the error's body as the ConstraintViolationDetails it is.
func (e *ConstraintViolationError) Model() *ConstraintViolationDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ConstraintViolationError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ConstraintViolationDetails as a *ConstraintViolationError.
func (o *ConstraintViolationDetails) rtrAPIError(failure *APIError) error {
	return &ConstraintViolationError{APIError: failure, model: o}
}
