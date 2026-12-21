// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ContactUpdateValidationDetails Constraints of one or more providers that use the contact do not allow the update.
type ContactUpdateValidationDetails struct {
	SrsDetails
	// Contact update errors, map of provider name and error message from that provider
	Errors map[string]string `json:"errors"`
}

type _ContactUpdateValidationDetails ContactUpdateValidationDetails

// NewContactUpdateValidationDetails returns a ContactUpdateValidationDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewContactUpdateValidationDetails(errors map[string]string, type_ string, message string) *ContactUpdateValidationDetails {
	this := ContactUpdateValidationDetails{}
	this.Type = type_
	this.Message = message
	this.Errors = errors
	return &this
}

// GetErrors returns the Errors field value
func (o *ContactUpdateValidationDetails) GetErrors() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}

	return o.Errors
}

func (o ContactUpdateValidationDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactUpdateValidationDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	toSerialize["errors"] = o.Errors
	return toSerialize, nil
}

func (o *ContactUpdateValidationDetails) UnmarshalJSON(data []byte) (err error) {
	// _ContactUpdateValidationDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ContactUpdateValidationDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		Errors map[string]string `json:"errors"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Errors = own.Errors
	return nil
}

// ContactUpdateValidationError is the error a call returns when the api answers with an error of type
// ContactUpdateValidationError, on whatever status. Find it with errors.As; Model() is the body as a
// *ContactUpdateValidationDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ContactUpdateValidationError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ContactUpdateValidationError struct {
	*APIError
	model *ContactUpdateValidationDetails
}

// Model returns the error's body as the ContactUpdateValidationDetails it is.
func (e *ContactUpdateValidationError) Model() *ContactUpdateValidationDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ContactUpdateValidationError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ContactUpdateValidationDetails as a *ContactUpdateValidationError.
func (o *ContactUpdateValidationDetails) rtrAPIError(failure *APIError) error {
	return &ContactUpdateValidationError{APIError: failure, model: o}
}
