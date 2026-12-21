// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UnrecognizedPropertyDetails The API does not recognize a property in the request: the field does not exist, or its value has the wrong type.
type UnrecognizedPropertyDetails struct {
	SrsDetails
	// The name of the unrecognized property
	Property string `json:"property"`
}

type _UnrecognizedPropertyDetails UnrecognizedPropertyDetails

// NewUnrecognizedPropertyDetails returns a UnrecognizedPropertyDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUnrecognizedPropertyDetails(property string, type_ string, message string) *UnrecognizedPropertyDetails {
	this := UnrecognizedPropertyDetails{}
	this.Type = type_
	this.Message = message
	this.Property = property
	return &this
}

// GetProperty returns the Property field value
func (o *UnrecognizedPropertyDetails) GetProperty() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Property
}

func (o UnrecognizedPropertyDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UnrecognizedPropertyDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	toSerialize["property"] = o.Property
	return toSerialize, nil
}

func (o *UnrecognizedPropertyDetails) UnmarshalJSON(data []byte) (err error) {
	// _UnrecognizedPropertyDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = UnrecognizedPropertyDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		Property string `json:"property"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Property = own.Property
	return nil
}

// UnrecognizedPropertyError is the error a call returns when the api answers with an error of type
// UnrecognizedPropertyException, on whatever status. Find it with errors.As; Model() is the body as a
// *UnrecognizedPropertyDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *UnrecognizedPropertyError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type UnrecognizedPropertyError struct {
	*APIError
	model *UnrecognizedPropertyDetails
}

// Model returns the error's body as the UnrecognizedPropertyDetails it is.
func (e *UnrecognizedPropertyError) Model() *UnrecognizedPropertyDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *UnrecognizedPropertyError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this UnrecognizedPropertyDetails as a *UnrecognizedPropertyError.
func (o *UnrecognizedPropertyDetails) rtrAPIError(failure *APIError) error {
	return &UnrecognizedPropertyError{APIError: failure, model: o}
}
