// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// InvalidMessage The API could not parse the request message, for example because of invalid JSON.
type InvalidMessage struct {
	SrsDetails
}

type _InvalidMessage InvalidMessage

// NewInvalidMessage returns a InvalidMessage with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInvalidMessage(type_ string, message string) *InvalidMessage {
	this := InvalidMessage{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o InvalidMessage) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InvalidMessage) toMap() (map[string]interface{}, error) {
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

func (o *InvalidMessage) UnmarshalJSON(data []byte) (err error) {
	// _InvalidMessage embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InvalidMessage{}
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

// InvalidMessageError is the error a call returns when the api answers with an error of type
// InvalidMessage, on whatever status. Find it with errors.As; Model() is the body as a
// *InvalidMessage. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *InvalidMessageError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type InvalidMessageError struct {
	*APIError
	model *InvalidMessage
}

// Model returns the error's body as the InvalidMessage it is.
func (e *InvalidMessageError) Model() *InvalidMessage {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *InvalidMessageError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this InvalidMessage as a *InvalidMessageError.
func (o *InvalidMessage) rtrAPIError(failure *APIError) error {
	return &InvalidMessageError{APIError: failure, model: o}
}
