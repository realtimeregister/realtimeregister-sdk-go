// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// RestoreDomainCommand Command to restore a domain.
type RestoreDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The reason for the restore
	Reason string `json:"reason"`
}

type _RestoreDomainCommand RestoreDomainCommand

// NewRestoreDomainCommand returns a RestoreDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRestoreDomainCommand(reason string) *RestoreDomainCommand {
	this := RestoreDomainCommand{}
	this.Reason = reason
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *RestoreDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *RestoreDomainCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetReason returns the Reason field value
func (o *RestoreDomainCommand) GetReason() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Reason
}

// SetReason sets field value
func (o *RestoreDomainCommand) SetReason(v string) {
	o.Reason = v
}

func (o RestoreDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RestoreDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	toSerialize["reason"] = o.Reason
	return toSerialize, nil
}

func (o *RestoreDomainCommand) UnmarshalJSON(data []byte) (err error) {
	varRestoreDomainCommand := _RestoreDomainCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRestoreDomainCommand)

	if err != nil {
		return err
	}

	*o = RestoreDomainCommand(varRestoreDomainCommand)

	return err
}
