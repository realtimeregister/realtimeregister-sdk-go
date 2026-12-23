// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ObjectExists An object with the same name already exists.
type ObjectExists struct {
	SrsDetails
	// The type of object that already exist
	ObjectType string `json:"objectType"`
	// The identifier of the object that already exist
	Identifier string `json:"identifier"`
	// The id of the conflicting process, when the existing object is a process of the same customer
	ProcessID *int64 `json:"processId,omitempty"`
}

type _ObjectExists ObjectExists

// NewObjectExists returns a ObjectExists with the properties the api requires, and no
// other: a property left unset is not sent.
func NewObjectExists(objectType string, identifier string, type_ string, message string) *ObjectExists {
	this := ObjectExists{}
	this.Type = type_
	this.Message = message
	this.ObjectType = objectType
	this.Identifier = identifier
	return &this
}

// GetObjectType returns the ObjectType field value
func (o *ObjectExists) GetObjectType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ObjectType
}

// GetIdentifier returns the Identifier field value
func (o *ObjectExists) GetIdentifier() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Identifier
}

// GetProcessID returns the ProcessID field value if set, zero value otherwise.
func (o *ObjectExists) GetProcessID() int64 {
	if o == nil || isNil(o.ProcessID) {
		var ret int64
		return ret
	}
	return *o.ProcessID
}

func (o ObjectExists) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ObjectExists) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	toSerialize["objectType"] = o.ObjectType
	toSerialize["identifier"] = o.Identifier
	if !isNil(o.ProcessID) {
		toSerialize["processId"] = o.ProcessID
	}
	return toSerialize, nil
}

func (o *ObjectExists) UnmarshalJSON(data []byte) (err error) {
	// _ObjectExists embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ObjectExists{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		ObjectType string `json:"objectType"`
		Identifier string `json:"identifier"`
		ProcessID  *int64 `json:"processId,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.ObjectType = own.ObjectType
	o.Identifier = own.Identifier
	o.ProcessID = own.ProcessID
	return nil
}

// ObjectExistsError is the error a call returns when the api answers with an error of type
// ObjectExists, on whatever status. Find it with errors.As; Model() is the body as a
// *ObjectExists. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ObjectExistsError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ObjectExistsError struct {
	*APIError
	model *ObjectExists
}

// Model returns the error's body as the ObjectExists it is.
func (e *ObjectExistsError) Model() *ObjectExists {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ObjectExistsError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ObjectExists as a *ObjectExistsError.
func (o *ObjectExists) rtrAPIError(failure *APIError) error {
	return &ObjectExistsError{APIError: failure, model: o}
}
