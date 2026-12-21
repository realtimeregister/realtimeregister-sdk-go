// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UnsupportedTLD The TLD is not supported.
type UnsupportedTLD struct {
	SrsDetails
}

type _UnsupportedTld UnsupportedTLD

// NewUnsupportedTLD returns a UnsupportedTLD with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUnsupportedTLD(type_ string, message string) *UnsupportedTLD {
	this := UnsupportedTLD{}
	this.Type = type_
	this.Message = message
	return &this
}

func (o UnsupportedTLD) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UnsupportedTLD) toMap() (map[string]interface{}, error) {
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

func (o *UnsupportedTLD) UnmarshalJSON(data []byte) (err error) {
	// _UnsupportedTld embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = UnsupportedTLD{}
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

// UnsupportedTLDError is the error a call returns when the api answers with an error of type
// UnsupportedTLD, on whatever status. Find it with errors.As; Model() is the body as a
// *UnsupportedTLD. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *UnsupportedTLDError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type UnsupportedTLDError struct {
	*APIError
	model *UnsupportedTLD
}

// Model returns the error's body as the UnsupportedTLD it is.
func (e *UnsupportedTLDError) Model() *UnsupportedTLD {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *UnsupportedTLDError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this UnsupportedTLD as a *UnsupportedTLDError.
func (o *UnsupportedTLD) rtrAPIError(failure *APIError) error {
	return &UnsupportedTLDError{APIError: failure, model: o}
}
