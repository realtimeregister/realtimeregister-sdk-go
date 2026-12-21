// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ObjectStatusProhibitsOperation The status of the object prohibits the requested operation.
type ObjectStatusProhibitsOperation struct {
	SrsDetails
}

type _ObjectStatusProhibitsOperation ObjectStatusProhibitsOperation

// NewObjectStatusProhibitsOperation returns a ObjectStatusProhibitsOperation with the properties the api requires, and no
// other: a property left unset is not sent.
func NewObjectStatusProhibitsOperation(type_ string, message string) *ObjectStatusProhibitsOperation {
	this := ObjectStatusProhibitsOperation{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o ObjectStatusProhibitsOperation) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ObjectStatusProhibitsOperation) toMap() (map[string]interface{}, error) {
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

func (o *ObjectStatusProhibitsOperation) UnmarshalJSON(data []byte) (err error) {
	// _ObjectStatusProhibitsOperation embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ObjectStatusProhibitsOperation{}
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

// ObjectStatusProhibitsOperationError is the error a call returns when the api answers with an error of type
// ObjectStatusProhibitsOperation, on whatever status. Find it with errors.As; Model() is the body as a
// *ObjectStatusProhibitsOperation. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ObjectStatusProhibitsOperationError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ObjectStatusProhibitsOperationError struct {
	*APIError
	model *ObjectStatusProhibitsOperation
}

// Model returns the error's body as the ObjectStatusProhibitsOperation it is.
func (e *ObjectStatusProhibitsOperationError) Model() *ObjectStatusProhibitsOperation {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ObjectStatusProhibitsOperationError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ObjectStatusProhibitsOperation as a *ObjectStatusProhibitsOperationError.
func (o *ObjectStatusProhibitsOperation) rtrAPIError(failure *APIError) error {
	return &ObjectStatusProhibitsOperationError{APIError: failure, model: o}
}
