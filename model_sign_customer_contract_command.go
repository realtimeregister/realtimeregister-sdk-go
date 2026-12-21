// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SignCustomerContractCommand The command of a contract sign process.
type SignCustomerContractCommand struct {
	SigneeName *string `json:"signeeName,omitempty"`
	SigneeIP   *string `json:"signeeIp,omitempty"`
}

// NewSignCustomerContractCommand returns a SignCustomerContractCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSignCustomerContractCommand() *SignCustomerContractCommand {
	this := SignCustomerContractCommand{}
	return &this
}

// GetSigneeName returns the SigneeName field value if set, zero value otherwise.
func (o *SignCustomerContractCommand) GetSigneeName() string {
	if o == nil || isNil(o.SigneeName) {
		var ret string
		return ret
	}
	return *o.SigneeName
}

// GetSigneeIP returns the SigneeIP field value if set, zero value otherwise.
func (o *SignCustomerContractCommand) GetSigneeIP() string {
	if o == nil || isNil(o.SigneeIP) {
		var ret string
		return ret
	}
	return *o.SigneeIP
}

func (o SignCustomerContractCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SignCustomerContractCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.SigneeName) {
		toSerialize["signeeName"] = o.SigneeName
	}
	if !isNil(o.SigneeIP) {
		toSerialize["signeeIp"] = o.SigneeIP
	}
	return toSerialize, nil
}
