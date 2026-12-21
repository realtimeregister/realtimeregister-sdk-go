// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// InternalTransferDomainCommand The command of a domain incomingInternalTransfer process.
type InternalTransferDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	Customer  string            `json:"customer"`
	// The handle of the contact to use as registrant
	Registrant string          `json:"registrant"`
	Contacts   []DomainContact `json:"contacts,omitempty"`
	// List of name servers to use for the domain name
	NS       []string               `json:"ns,omitempty"`
	KeyData  []DomainCommandKeyData `json:"keyData,omitempty"`
	Zone     *CommandZone           `json:"zone,omitempty"`
	Authcode *string                `json:"authcode,omitempty"`
	// The registration period in months, validation is TLD specific
	Period          *int32        `json:"period,omitempty"`
	AutoRenew       *bool         `json:"autoRenew,omitempty"`
	PrivacyProtect  *bool         `json:"privacyProtect,omitempty"`
	DesignatedAgent *ApprovalType `json:"designatedAgent,omitempty"`
}

type _InternalTransferDomainCommand InternalTransferDomainCommand

// NewInternalTransferDomainCommand returns a InternalTransferDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewInternalTransferDomainCommand(customer string, registrant string) *InternalTransferDomainCommand {
	this := InternalTransferDomainCommand{}
	this.Customer = customer
	this.Registrant = registrant
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// GetCustomer returns the Customer field value
func (o *InternalTransferDomainCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetRegistrant returns the Registrant field value
func (o *InternalTransferDomainCommand) GetRegistrant() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registrant
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetKeyData() []DomainCommandKeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []DomainCommandKeyData
		return ret
	}
	return o.KeyData
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetZone() CommandZone {
	if o == nil || isNil(o.Zone) {
		var ret CommandZone
		return ret
	}
	return *o.Zone
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// GetDesignatedAgent returns the DesignatedAgent field value if set, zero value otherwise.
func (o *InternalTransferDomainCommand) GetDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.DesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.DesignatedAgent
}

func (o InternalTransferDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InternalTransferDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	toSerialize["customer"] = o.Customer
	toSerialize["registrant"] = o.Registrant
	if !isNil(o.Contacts) {
		toSerialize["contacts"] = o.Contacts
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	if !isNil(o.Zone) {
		toSerialize["zone"] = o.Zone
	}
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.PrivacyProtect) {
		toSerialize["privacyProtect"] = o.PrivacyProtect
	}
	if !isNil(o.DesignatedAgent) {
		toSerialize["designatedAgent"] = o.DesignatedAgent
	}
	return toSerialize, nil
}

func (o *InternalTransferDomainCommand) UnmarshalJSON(data []byte) (err error) {
	varInternalTransferDomainCommand := _InternalTransferDomainCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varInternalTransferDomainCommand)

	if err != nil {
		return err
	}

	*o = InternalTransferDomainCommand(varInternalTransferDomainCommand)

	return err
}
