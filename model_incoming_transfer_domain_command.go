// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// IncomingTransferDomainCommand Command to start an incoming domain transfer.
type IncomingTransferDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The handle of the contact to use as registrant
	Registrant string `json:"registrant"`
	// Domain contacts and their role
	Contacts []DomainContact `json:"contacts,omitempty"`
	// List of name servers
	//   * When specified with values, the name servers will be changed during the transfer to the specified list
	//   * When specified as empty list, the name servers will be removed during the transfer
	//   * When not specified, the name servers will not be changed during the transfer
	NS []string `json:"ns,omitempty"`
	// DNSSEC key data
	//   * When specified with values, the DNSSEC records will be changed during the transfer to the specified list
	//   * When specified as empty list, the DNSSEC records will be removed during the transfer
	//   * When not specified, the DNSSEC records will not be changed during the transfer
	KeyData []KeyData `json:"keyData,omitempty"`
	// DNS template to use for the domain name, transform an existing zone of the specified service into a managed zone or creates a new managed zone if not found. Vanity name servers can be specified on the "ns" field.
	Zone *CommandZone `json:"zone,omitempty"`
	// The current auth code for the domain name
	Authcode *string `json:"authcode,omitempty"`
	// The period to add to the domain during the transfer in months, defaults to the minimum period allowed by the registry
	Period *int32 `json:"period,omitempty"`
	// If set to False, the domain will not be auto renewed upon expiration, defaults to True
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// If set to True, privacy protect will be enabled, defaults to the 'Privacy Protect' setting in your account
	PrivacyProtect *bool `json:"privacyProtect,omitempty"`
	// Indicates for whom you are acting as a designated agent. If a registry does not allow you to be designated agent or interaction with the registrant is still required this parameter is silently ignored. You cannot act as designated agent for the old registrant until the domain is in your account. To use this field with any other value then "NONE" the requesting user must have the `DESIGNATED_AGENT` permission.
	DesignatedAgent *ApprovalType `json:"designatedAgent,omitempty"`
}

type _IncomingTransferDomainCommand IncomingTransferDomainCommand

// NewIncomingTransferDomainCommand returns a IncomingTransferDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewIncomingTransferDomainCommand(registrant string) *IncomingTransferDomainCommand {
	this := IncomingTransferDomainCommand{}
	this.Registrant = registrant
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *IncomingTransferDomainCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// SetCustomer sets the Customer field.
func (o *IncomingTransferDomainCommand) SetCustomer(v string) {
	o.Customer = &v
}

// GetRegistrant returns the Registrant field value
func (o *IncomingTransferDomainCommand) GetRegistrant() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registrant
}

// SetRegistrant sets field value
func (o *IncomingTransferDomainCommand) SetRegistrant(v string) {
	o.Registrant = v
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// SetContacts sets the Contacts field.
func (o *IncomingTransferDomainCommand) SetContacts(v []DomainContact) {
	o.Contacts = v
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// SetNS sets the NS field.
func (o *IncomingTransferDomainCommand) SetNS(v []string) {
	o.NS = v
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// SetKeyData sets the KeyData field.
func (o *IncomingTransferDomainCommand) SetKeyData(v []KeyData) {
	o.KeyData = v
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetZone() CommandZone {
	if o == nil || isNil(o.Zone) {
		var ret CommandZone
		return ret
	}
	return *o.Zone
}

// SetZone sets the Zone field.
func (o *IncomingTransferDomainCommand) SetZone(v CommandZone) {
	o.Zone = &v
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// SetAuthcode sets the Authcode field.
func (o *IncomingTransferDomainCommand) SetAuthcode(v string) {
	o.Authcode = &v
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// SetPeriod sets the Period field.
func (o *IncomingTransferDomainCommand) SetPeriod(v int32) {
	o.Period = &v
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// SetAutoRenew sets the AutoRenew field.
func (o *IncomingTransferDomainCommand) SetAutoRenew(v bool) {
	o.AutoRenew = &v
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// SetPrivacyProtect sets the PrivacyProtect field.
func (o *IncomingTransferDomainCommand) SetPrivacyProtect(v bool) {
	o.PrivacyProtect = &v
}

// GetDesignatedAgent returns the DesignatedAgent field value if set, zero value otherwise.
func (o *IncomingTransferDomainCommand) GetDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.DesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.DesignatedAgent
}

// SetDesignatedAgent sets the DesignatedAgent field.
func (o *IncomingTransferDomainCommand) SetDesignatedAgent(v ApprovalType) {
	o.DesignatedAgent = &v
}

func (o IncomingTransferDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o IncomingTransferDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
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

func (o *IncomingTransferDomainCommand) UnmarshalJSON(data []byte) (err error) {
	varIncomingTransferDomainCommand := _IncomingTransferDomainCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varIncomingTransferDomainCommand)

	if err != nil {
		return err
	}

	*o = IncomingTransferDomainCommand(varIncomingTransferDomainCommand)

	return err
}
