// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SendSubscriberAgreementCommand Command to send a subscriber agreement.
type SendSubscriberAgreementCommand struct {
	// The recipient of the subscriber agreement
	Email string `json:"email"`
	// The language to send the subscriber agreement in
	Language *string `json:"language,omitempty"`
}

type _SendSubscriberAgreementCommand SendSubscriberAgreementCommand

// NewSendSubscriberAgreementCommand returns a SendSubscriberAgreementCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSendSubscriberAgreementCommand(email string) *SendSubscriberAgreementCommand {
	this := SendSubscriberAgreementCommand{}
	this.Email = email
	return &this
}

// GetEmail returns the Email field value
func (o *SendSubscriberAgreementCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// SetEmail sets field value
func (o *SendSubscriberAgreementCommand) SetEmail(v string) {
	o.Email = v
}

// GetLanguage returns the Language field value if set, zero value otherwise.
func (o *SendSubscriberAgreementCommand) GetLanguage() string {
	if o == nil || isNil(o.Language) {
		var ret string
		return ret
	}
	return *o.Language
}

// SetLanguage sets the Language field.
func (o *SendSubscriberAgreementCommand) SetLanguage(v string) {
	o.Language = &v
}

func (o SendSubscriberAgreementCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SendSubscriberAgreementCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["email"] = o.Email
	if !isNil(o.Language) {
		toSerialize["language"] = o.Language
	}
	return toSerialize, nil
}

func (o *SendSubscriberAgreementCommand) UnmarshalJSON(data []byte) (err error) {
	varSendSubscriberAgreementCommand := _SendSubscriberAgreementCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSendSubscriberAgreementCommand)

	if err != nil {
		return err
	}

	*o = SendSubscriberAgreementCommand(varSendSubscriberAgreementCommand)

	return err
}
