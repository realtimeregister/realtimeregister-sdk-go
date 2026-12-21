// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ProviderUnavailable The provider for the TLD is not available at this moment. When the downtime is scheduled, startDate and endDate give its window.
type ProviderUnavailable struct {
	SrsDetails
	// If downtime is scheduled the start date of the downtime
	StartDate *time.Time `json:"startDate,omitempty"`
	// If downtime is scheduled the end date of the downtime
	EndDate *time.Time `json:"endDate,omitempty"`
}

type _ProviderUnavailable ProviderUnavailable

// NewProviderUnavailable returns a ProviderUnavailable with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderUnavailable(type_ string, message string) *ProviderUnavailable {
	this := ProviderUnavailable{}
	this.Type = type_
	this.Message = message
	return &this
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *ProviderUnavailable) GetStartDate() time.Time {
	if o == nil || isNil(o.StartDate) {
		var ret time.Time
		return ret
	}
	return *o.StartDate
}

// GetEndDate returns the EndDate field value if set, zero value otherwise.
func (o *ProviderUnavailable) GetEndDate() time.Time {
	if o == nil || isNil(o.EndDate) {
		var ret time.Time
		return ret
	}
	return *o.EndDate
}

func (o ProviderUnavailable) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderUnavailable) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	if !isNil(o.StartDate) {
		toSerialize["startDate"] = o.StartDate
	}
	if !isNil(o.EndDate) {
		toSerialize["endDate"] = o.EndDate
	}
	return toSerialize, nil
}

func (o *ProviderUnavailable) UnmarshalJSON(data []byte) (err error) {
	// _ProviderUnavailable embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ProviderUnavailable{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		StartDate *time.Time `json:"startDate,omitempty"`
		EndDate   *time.Time `json:"endDate,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.StartDate = own.StartDate
	o.EndDate = own.EndDate
	return nil
}

// ProviderUnavailableError is the error a call returns when the api answers with an error of type
// ProviderUnavailable, on whatever status. Find it with errors.As; Model() is the body as a
// *ProviderUnavailable. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *ProviderUnavailableError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type ProviderUnavailableError struct {
	*APIError
	model *ProviderUnavailable
}

// Model returns the error's body as the ProviderUnavailable it is.
func (e *ProviderUnavailableError) Model() *ProviderUnavailable {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *ProviderUnavailableError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this ProviderUnavailable as a *ProviderUnavailableError.
func (o *ProviderUnavailable) rtrAPIError(failure *APIError) error {
	return &ProviderUnavailableError{APIError: failure, model: o}
}
