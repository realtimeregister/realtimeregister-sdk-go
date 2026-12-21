// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// OutgoingTransferDomainCommand The command of a domain outgoingTransfer process.
type OutgoingTransferDomainCommand struct {
	Registrar   *string         `json:"registrar,omitempty"`
	RequestDate *time.Time      `json:"requestDate,omitempty"`
	ActionDate  *time.Time      `json:"actionDate,omitempty"`
	ExpiryDate  *time.Time      `json:"expiryDate,omitempty"`
	Status      *RegistryStatus `json:"status,omitempty"`
}

// NewOutgoingTransferDomainCommand returns a OutgoingTransferDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewOutgoingTransferDomainCommand() *OutgoingTransferDomainCommand {
	this := OutgoingTransferDomainCommand{}
	return &this
}

// GetRegistrar returns the Registrar field value if set, zero value otherwise.
func (o *OutgoingTransferDomainCommand) GetRegistrar() string {
	if o == nil || isNil(o.Registrar) {
		var ret string
		return ret
	}
	return *o.Registrar
}

// GetRequestDate returns the RequestDate field value if set, zero value otherwise.
func (o *OutgoingTransferDomainCommand) GetRequestDate() time.Time {
	if o == nil || isNil(o.RequestDate) {
		var ret time.Time
		return ret
	}
	return *o.RequestDate
}

// GetActionDate returns the ActionDate field value if set, zero value otherwise.
func (o *OutgoingTransferDomainCommand) GetActionDate() time.Time {
	if o == nil || isNil(o.ActionDate) {
		var ret time.Time
		return ret
	}
	return *o.ActionDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *OutgoingTransferDomainCommand) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *OutgoingTransferDomainCommand) GetStatus() RegistryStatus {
	if o == nil || isNil(o.Status) {
		var ret RegistryStatus
		return ret
	}
	return *o.Status
}

func (o OutgoingTransferDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OutgoingTransferDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Registrar) {
		toSerialize["registrar"] = o.Registrar
	}
	if !isNil(o.RequestDate) {
		toSerialize["requestDate"] = o.RequestDate
	}
	if !isNil(o.ActionDate) {
		toSerialize["actionDate"] = o.ActionDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	return toSerialize, nil
}
