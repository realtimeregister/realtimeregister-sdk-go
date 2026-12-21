// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// InternalOutgoingTransferDomainProcess A process started with a InternalOutgoingTransferDomainCommand
type InternalOutgoingTransferDomainProcess struct {
	Process
	// The command of a domain outgoingInternalTransfer process.
	Command map[string]interface{} `json:"command"`
}

type _InternalOutgoingTransferDomainProcess InternalOutgoingTransferDomainProcess

// NewInternalOutgoingTransferDomainProcess returns a InternalOutgoingTransferDomainProcess with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInternalOutgoingTransferDomainProcess(command map[string]interface{}, iD int64, user string, customer string, status ProcessStatus, createdDate time.Time, type_ string, action string, commandType string) *InternalOutgoingTransferDomainProcess {
	this := InternalOutgoingTransferDomainProcess{}
	this.Command = command
	this.ID = iD
	this.User = user
	this.Customer = customer
	this.Status = status
	this.CreatedDate = createdDate
	this.Type = type_
	this.Action = action
	this.CommandType = commandType
	return &this
}

// GetCommand returns the Command field value
func (o *InternalOutgoingTransferDomainProcess) GetCommand() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}

	return o.Command
}

func (o InternalOutgoingTransferDomainProcess) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InternalOutgoingTransferDomainProcess) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedProcess, errProcess := json.Marshal(o.Process)
	if errProcess != nil {
		return map[string]interface{}{}, errProcess
	}
	errProcess = json.Unmarshal([]byte(serializedProcess), &toSerialize)
	if errProcess != nil {
		return map[string]interface{}{}, errProcess
	}
	toSerialize["command"] = o.Command
	return toSerialize, nil
}

func (o *InternalOutgoingTransferDomainProcess) UnmarshalJSON(data []byte) (err error) {
	// _InternalOutgoingTransferDomainProcess embeds Process, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = InternalOutgoingTransferDomainProcess{}
	if err = rtrUnmarshal(data, &o.Process); err != nil {
		return err
	}
	var own struct {
		Command map[string]interface{} `json:"command"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Command = own.Command
	return nil
}
