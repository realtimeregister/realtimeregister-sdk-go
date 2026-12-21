// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// PushTransferDomainCommand Command to push a domain transfer to another registrar.
type PushTransferDomainCommand struct {
	// The recipient registrar of the domain
	Recipient string `json:"recipient"`
}

type _PushTransferDomainCommand PushTransferDomainCommand

// NewPushTransferDomainCommand returns a PushTransferDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPushTransferDomainCommand(recipient string) *PushTransferDomainCommand {
	this := PushTransferDomainCommand{}
	this.Recipient = recipient
	return &this
}

// GetRecipient returns the Recipient field value
func (o *PushTransferDomainCommand) GetRecipient() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Recipient
}

// SetRecipient sets field value
func (o *PushTransferDomainCommand) SetRecipient(v string) {
	o.Recipient = v
}

func (o PushTransferDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o PushTransferDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["recipient"] = o.Recipient
	return toSerialize, nil
}

func (o *PushTransferDomainCommand) UnmarshalJSON(data []byte) (err error) {
	varPushTransferDomainCommand := _PushTransferDomainCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varPushTransferDomainCommand)

	if err != nil {
		return err
	}

	*o = PushTransferDomainCommand(varPushTransferDomainCommand)

	return err
}
