// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DepositTooSmallDetails The deposit amount is less than the required minimum.
type DepositTooSmallDetails struct {
	SrsDetails
	// The minimum deposit amount, in cents
	MinimumAmount int64 `json:"minimumAmount"`
}

type _DepositTooSmallDetails DepositTooSmallDetails

// NewDepositTooSmallDetails returns a DepositTooSmallDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDepositTooSmallDetails(minimumAmount int64, type_ string, message string) *DepositTooSmallDetails {
	this := DepositTooSmallDetails{}
	this.Type = type_
	this.Message = message
	this.MinimumAmount = minimumAmount
	return &this
}

// GetMinimumAmount returns the MinimumAmount field value
func (o *DepositTooSmallDetails) GetMinimumAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.MinimumAmount
}

func (o DepositTooSmallDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DepositTooSmallDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	toSerialize["minimumAmount"] = o.MinimumAmount
	return toSerialize, nil
}

func (o *DepositTooSmallDetails) UnmarshalJSON(data []byte) (err error) {
	// _DepositTooSmallDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = DepositTooSmallDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		MinimumAmount int64 `json:"minimumAmount"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.MinimumAmount = own.MinimumAmount
	return nil
}

// DepositTooSmallError is the error a call returns when the api answers with an error of type
// DepositTooSmallException, on whatever status. Find it with errors.As; Model() is the body as a
// *DepositTooSmallDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *DepositTooSmallError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type DepositTooSmallError struct {
	*APIError
	model *DepositTooSmallDetails
}

// Model returns the error's body as the DepositTooSmallDetails it is.
func (e *DepositTooSmallError) Model() *DepositTooSmallDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *DepositTooSmallError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this DepositTooSmallDetails as a *DepositTooSmallError.
func (o *DepositTooSmallDetails) rtrAPIError(failure *APIError) error {
	return &DepositTooSmallError{APIError: failure, model: o}
}
