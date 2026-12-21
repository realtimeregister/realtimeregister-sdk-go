// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ObjectDoesNotExist A referenced object does not exist.
type ObjectDoesNotExist struct {
	SrsDetails
	// The type of object that does not exist
	ObjectType string `json:"objectType"`
	// The identifier of the object that does not exist
	Identifier string `json:"identifier"`
}

type _ObjectDoesNotExist ObjectDoesNotExist

// NewObjectDoesNotExist returns a ObjectDoesNotExist with the properties the api requires, and no
// other: a property left unset is not sent.
func NewObjectDoesNotExist(objectType string, identifier string, type_ string, message string) *ObjectDoesNotExist {
	this := ObjectDoesNotExist{}
	this.Type = type_
	this.Message = message
	this.ObjectType = objectType
	this.Identifier = identifier
	return &this
}

// GetObjectType returns the ObjectType field value
func (o *ObjectDoesNotExist) GetObjectType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ObjectType
}

// GetIdentifier returns the Identifier field value
func (o *ObjectDoesNotExist) GetIdentifier() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Identifier
}

func (o ObjectDoesNotExist) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ObjectDoesNotExist) toMap() (map[string]interface{}, error) {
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
	return toSerialize, nil
}

func (o *ObjectDoesNotExist) UnmarshalJSON(data []byte) (err error) {
	// _ObjectDoesNotExist embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ObjectDoesNotExist{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		ObjectType string `json:"objectType"`
		Identifier string `json:"identifier"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.ObjectType = own.ObjectType
	o.Identifier = own.Identifier
	return nil
}

// ObjectDoesNotExistError is the error a call returns when the api answers with an error of type
// ObjectDoesNotExist, on whatever status. Find it with errors.As; Model() is the body as a
// *ObjectDoesNotExist. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ObjectDoesNotExistError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ObjectDoesNotExistError struct {
	*APIError
	model *ObjectDoesNotExist
}

// Model returns the error's body as the ObjectDoesNotExist it is.
func (e *ObjectDoesNotExistError) Model() *ObjectDoesNotExist {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ObjectDoesNotExistError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ObjectDoesNotExist as a *ObjectDoesNotExistError.
func (o *ObjectDoesNotExist) rtrAPIError(failure *APIError) error {
	return &ObjectDoesNotExistError{APIError: failure, model: o}
}
