// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// NoContractDetails No contract is active for the product.
type NoContractDetails struct {
	SrsDetails
}

type _NoContractDetails NoContractDetails

// NewNoContractDetails returns a NoContractDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewNoContractDetails(type_ string, message string) *NoContractDetails {
	this := NoContractDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o NoContractDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o NoContractDetails) toMap() (map[string]interface{}, error) {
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

func (o *NoContractDetails) UnmarshalJSON(data []byte) (err error) {
	// _NoContractDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = NoContractDetails{}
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

// NoContractError is the error a call returns when the api answers with an error of type
// NoContractException, on whatever status. Find it with errors.As; Model() is the body as a
// *NoContractDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *NoContractError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type NoContractError struct {
	*APIError
	model *NoContractDetails
}

// Model returns the error's body as the NoContractDetails it is.
func (e *NoContractError) Model() *NoContractDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *NoContractError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this NoContractDetails as a *NoContractError.
func (o *NoContractDetails) rtrAPIError(failure *APIError) error {
	return &NoContractError{APIError: failure, model: o}
}
