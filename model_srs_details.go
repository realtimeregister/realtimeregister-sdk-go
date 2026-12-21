// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SrsDetails Base type for all API error responses, discriminated by the 'type' field
type SrsDetails struct {
	// The type of error
	Type string `json:"type"`
	// The textual error message
	Message string `json:"message"`
	// the json this was read from, for Concrete() - the fields of the type the
	// type names are not on this one
	rtrRaw json.RawMessage
}

type _SrsDetails SrsDetails

// NewSrsDetails returns a SrsDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSrsDetails(type_ string, message string) *SrsDetails {
	this := SrsDetails{}
	this.Type = type_
	this.Message = message
	return &this
}

// GetType returns the Type field value
func (o *SrsDetails) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetMessage returns the Message field value
func (o *SrsDetails) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Message
}

func (o SrsDetails) MarshalJSON() ([]byte, error) {
	// one read from the api is written as it was sent: the fields of the type its
	// type names are not on this one, and toMap would leave them out
	if o.rtrRaw != nil {
		return o.rtrRaw, nil
	}
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SrsDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["type"] = o.Type
	toSerialize["message"] = o.Message
	return toSerialize, nil
}

func (o *SrsDetails) UnmarshalJSON(data []byte) (err error) {
	varSrsDetails := _SrsDetails{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSrsDetails)

	if err != nil {
		return err
	}

	*o = SrsDetails(varSrsDetails)
	// a copy: data is the decoder's buffer, not this value's to keep
	o.rtrRaw = append(json.RawMessage(nil), data...)

	return err
}

// AnySrsDetails is a *SrsDetails, or a pointer to a type that extends it: what
// Concrete returns, for a type switch.
type AnySrsDetails interface {
	rtrSrsDetails() *SrsDetails
}

func (o *SrsDetails) rtrSrsDetails() *SrsDetails {
	return o
}

// Concrete returns the SrsDetails as the type its type names, for a type
// switch: a *SrsDetails for a value that names SrsDetails itself, for one this client
// does not know yet (a type the api adds later still reads), and for one built in code
// rather than read from the api.
func (o *SrsDetails) Concrete() (AnySrsDetails, error) {
	if o == nil || o.rtrRaw == nil {
		return o, nil
	}
	var concrete AnySrsDetails
	switch o.GetType() {
	case "AuthcodeInvalidError":
		concrete = &AuthcodeInvalidDetails{}
	case "BillableAcknowledgmentNeededException":
		concrete = &BillableAcknowledgmentNeededDetails{}
	case "ConstraintViolationException":
		concrete = &ConstraintViolationDetails{}
	case "ContactUpdateValidationError":
		concrete = &ContactUpdateValidationDetails{}
	case "DepositTooSmallException":
		concrete = &DepositTooSmallDetails{}
	case "DnsConfigurationException":
		concrete = &DNSConfigurationDetails{}
	case "InsufficientCreditException":
		concrete = &InsufficientCreditDetails{}
	case "InternalSRSError":
		concrete = &InternalSRSDetails{}
	case "InvalidCSRException":
		concrete = &InvalidCSRDetails{}
	case "InvalidMessage":
		concrete = &InvalidMessage{}
	case "NoContractException":
		concrete = &NoContractDetails{}
	case "ObjectDoesNotExist":
		concrete = &ObjectDoesNotExist{}
	case "ObjectExists":
		concrete = &ObjectExists{}
	case "ObjectStatusProhibitsOperation":
		concrete = &ObjectStatusProhibitsOperation{}
	case "ProcessError":
		concrete = &ProcessDetails{}
	case "ProcessStatusProhibitsResume":
		concrete = &ProcessStatusProhibitsResume{}
	case "ProviderConnectionError":
		concrete = &ProviderConnectionDetails{}
	case "ProviderUnavailable":
		concrete = &ProviderUnavailable{}
	case "UnrecognizedPropertyException":
		concrete = &UnrecognizedPropertyDetails{}
	case "UnsupportedTld":
		concrete = &UnsupportedTLD{}
	case "ValidationError":
		concrete = &ValidationDetails{}
	default:
		return o, nil
	}
	if err := rtrUnmarshal(o.rtrRaw, concrete); err != nil {
		return nil, err
	}
	return concrete, nil
}
