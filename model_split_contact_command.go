// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SplitContactCommand Command to split a contact.
type SplitContactCommand struct {
	// The handle for the new contact
	NewHandle string `json:"newHandle"`
	// The registries to move to the new contact
	Registries []string `json:"registries,omitempty"`
}

type _SplitContactCommand SplitContactCommand

// NewSplitContactCommand returns a SplitContactCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSplitContactCommand(newHandle string) *SplitContactCommand {
	this := SplitContactCommand{}
	this.NewHandle = newHandle
	return &this
}

// GetNewHandle returns the NewHandle field value
func (o *SplitContactCommand) GetNewHandle() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.NewHandle
}

// SetNewHandle sets field value
func (o *SplitContactCommand) SetNewHandle(v string) {
	o.NewHandle = v
}

// GetRegistries returns the Registries field value if set, zero value otherwise.
func (o *SplitContactCommand) GetRegistries() []string {
	if o == nil || isNil(o.Registries) {
		var ret []string
		return ret
	}
	return o.Registries
}

// SetRegistries sets the Registries field.
func (o *SplitContactCommand) SetRegistries(v []string) {
	o.Registries = v
}

func (o SplitContactCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SplitContactCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["newHandle"] = o.NewHandle
	if !isNil(o.Registries) {
		toSerialize["registries"] = o.Registries
	}
	return toSerialize, nil
}

func (o *SplitContactCommand) UnmarshalJSON(data []byte) (err error) {
	varSplitContactCommand := _SplitContactCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSplitContactCommand)

	if err != nil {
		return err
	}

	*o = SplitContactCommand(varSplitContactCommand)

	return err
}
