// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DNSConfigurationDetails The DNS records contain errors.
type DNSConfigurationDetails struct {
	SrsDetails
	// DNS record errors, map of record index in request and the error(s) encounter in the record. The inner map contains the field(s) with the associated error message
	Errors map[string]map[string][]string `json:"errors,omitempty"`
	// DNS record conflicts, map of record index in request and the list of record indexes of conflicting records
	Conflicts map[string][]int32 `json:"conflicts,omitempty"`
}

type _DnsConfigurationDetails DNSConfigurationDetails

// NewDNSConfigurationDetails returns a DNSConfigurationDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSConfigurationDetails(type_ string, message string) *DNSConfigurationDetails {
	this := DNSConfigurationDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

// GetErrors returns the Errors field value if set, zero value otherwise.
func (o *DNSConfigurationDetails) GetErrors() map[string]map[string][]string {
	if o == nil || isNil(o.Errors) {
		var ret map[string]map[string][]string
		return ret
	}
	return o.Errors
}

// GetConflicts returns the Conflicts field value if set, zero value otherwise.
func (o *DNSConfigurationDetails) GetConflicts() map[string][]int32 {
	if o == nil || isNil(o.Conflicts) {
		var ret map[string][]int32
		return ret
	}
	return o.Conflicts
}

func (o DNSConfigurationDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSConfigurationDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	if !isNil(o.Errors) {
		toSerialize["errors"] = o.Errors
	}
	if !isNil(o.Conflicts) {
		toSerialize["conflicts"] = o.Conflicts
	}
	return toSerialize, nil
}

func (o *DNSConfigurationDetails) UnmarshalJSON(data []byte) (err error) {
	// _DnsConfigurationDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = DNSConfigurationDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		Errors    map[string]map[string][]string `json:"errors,omitempty"`
		Conflicts map[string][]int32             `json:"conflicts,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Errors = own.Errors
	o.Conflicts = own.Conflicts
	return nil
}

// DNSConfigurationError is the error a call returns when the api answers with an error of type
// DnsConfigurationException, on whatever status. Find it with errors.As; Model() is the body as a
// *DNSConfigurationDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *DNSConfigurationError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type DNSConfigurationError struct {
	*APIError
	model *DNSConfigurationDetails
}

// Model returns the error's body as the DNSConfigurationDetails it is.
func (e *DNSConfigurationError) Model() *DNSConfigurationDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *DNSConfigurationError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this DNSConfigurationDetails as a *DNSConfigurationError.
func (o *DNSConfigurationDetails) rtrAPIError(failure *APIError) error {
	return &DNSConfigurationError{APIError: failure, model: o}
}
