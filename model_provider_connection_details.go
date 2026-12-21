// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ProviderConnectionDetails The connection to the provider failed. Try again later.
type ProviderConnectionDetails struct {
	SrsDetails
}

type _ProviderConnectionDetails ProviderConnectionDetails

// NewProviderConnectionDetails returns a ProviderConnectionDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderConnectionDetails(type_ string, message string) *ProviderConnectionDetails {
	this := ProviderConnectionDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o ProviderConnectionDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderConnectionDetails) toMap() (map[string]interface{}, error) {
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

func (o *ProviderConnectionDetails) UnmarshalJSON(data []byte) (err error) {
	// _ProviderConnectionDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ProviderConnectionDetails{}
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

// ProviderConnectionError is the error a call returns when the api answers with an error of type
// ProviderConnectionError, on whatever status. Find it with errors.As; Model() is the body as a
// *ProviderConnectionDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ProviderConnectionError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ProviderConnectionError struct {
	*APIError
	model *ProviderConnectionDetails
}

// Model returns the error's body as the ProviderConnectionDetails it is.
func (e *ProviderConnectionError) Model() *ProviderConnectionDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ProviderConnectionError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ProviderConnectionDetails as a *ProviderConnectionError.
func (o *ProviderConnectionDetails) rtrAPIError(failure *APIError) error {
	return &ProviderConnectionError{APIError: failure, model: o}
}
