// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// BillableAcknowledgmentNeededDetails This error is caused by a mechanism designed to prevent unintentional charges to your account, in certain cases we need explicit
// consent to charges being made. Generally speaking actions you explicitly request and are commonly charged do not need consent,
// implicit charges need consent. Within the response body a quote for the requested action is included.
//
// Renew domain, automatic domain renewal and restore domain never need explicit consent, you have already consented to the charges
// when the domain was created or transferred.
//
// When needed you can further restrict yourself by adding billables that normally do not need consent with a quantity of zero (0),
// when you do this and a billable of that type would need be charged it will trigger this error.
//
// ***Requests using this mechanism***
//
//	| Request           | Actions without need for consent                 | Actions with need for consent                             |
//	|-------------------|--------------------------------------------------|-----------------------------------------------------------|
//	| Register domain   | CREATE (non-premium), RENEW, PRIVACY_PROTECT     | LOCAL_CONTACT, CREATE (premium)                           |
//	| Update domain     |                                                  | UPDATE, REGISTRANT_CHANGE, PRIVACY_PROTECT, LOCAL_CONTACT |
//	| Renew domain      | RENEW (non-premium)                              | RENEW (premium)                                           |
//	| Transfer domain   | TRANSFER (non-premium), RENEW, PRIVACY_PROTECT   | TRANSFER (premium), LOCAL_CONTACT, TRANSFER_RESTORE       |
type BillableAcknowledgmentNeededDetails struct {
	SrsDetails
	// The quote
	Quote Quote `json:"quote"`
}

type _BillableAcknowledgmentNeededDetails BillableAcknowledgmentNeededDetails

// NewBillableAcknowledgmentNeededDetails returns a BillableAcknowledgmentNeededDetails with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBillableAcknowledgmentNeededDetails(quote Quote, type_ string, message string) *BillableAcknowledgmentNeededDetails {
	this := BillableAcknowledgmentNeededDetails{}
	this.Type = type_
	this.Message = message
	this.Quote = quote
	return &this
}

// GetQuote returns the Quote field value
func (o *BillableAcknowledgmentNeededDetails) GetQuote() Quote {
	if o == nil {
		var ret Quote
		return ret
	}

	return o.Quote
}

func (o BillableAcknowledgmentNeededDetails) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BillableAcknowledgmentNeededDetails) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedSrsDetails, errSrsDetails := json.Marshal(o.SrsDetails)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	errSrsDetails = json.Unmarshal([]byte(serializedSrsDetails), &toSerialize)
	if errSrsDetails != nil {
		return map[string]interface{}{}, errSrsDetails
	}
	toSerialize["quote"] = o.Quote
	return toSerialize, nil
}

func (o *BillableAcknowledgmentNeededDetails) UnmarshalJSON(data []byte) (err error) {
	// _BillableAcknowledgmentNeededDetails embeds SrsDetails, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = BillableAcknowledgmentNeededDetails{}
	if err = rtrUnmarshal(data, &o.SrsDetails); err != nil {
		return err
	}
	var own struct {
		Quote Quote `json:"quote"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Quote = own.Quote
	return nil
}

// BillableAcknowledgmentNeededError is the error a call returns when the api answers with an error of type
// BillableAcknowledgmentNeededException, on whatever status. Find it with errors.As; Model() is the body as a
// *BillableAcknowledgmentNeededDetails. It unwraps to the *APIError every error of a call is, whose status,
// body and process id it shares:
//
//	var failure *BillableAcknowledgmentNeededError
//	if errors.As(err, &failure) {
//		_ = failure.Model().GetMessage()
//	}
type BillableAcknowledgmentNeededError struct {
	*APIError
	model *BillableAcknowledgmentNeededDetails
}

// Model returns the error's body as the BillableAcknowledgmentNeededDetails it is.
func (e *BillableAcknowledgmentNeededError) Model() *BillableAcknowledgmentNeededDetails {
	return e.model
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *BillableAcknowledgmentNeededError) Unwrap() error {
	return e.APIError
}

// rtrAPIError wraps an api error whose body is this BillableAcknowledgmentNeededDetails as a *BillableAcknowledgmentNeededError.
func (o *BillableAcknowledgmentNeededDetails) rtrAPIError(failure *APIError) error {
	return &BillableAcknowledgmentNeededError{APIError: failure, model: o}
}
