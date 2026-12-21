// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// AutoUpdateDomainCommand The command of a domain autoUpdate process.
type AutoUpdateDomainCommand struct {
	Registrant *string         `json:"registrant,omitempty"`
	Contacts   []DomainContact `json:"contacts,omitempty"`
	// List of name servers to use for the domain name
	NS        []string               `json:"ns,omitempty"`
	KeyData   []DomainCommandKeyData `json:"keyData,omitempty"`
	DSData    []DomainCommandDSData  `json:"dsData,omitempty"`
	Authcode  *string                `json:"authcode,omitempty"`
	Status    []DomainStatus         `json:"status,omitempty"`
	AutoRenew *bool                  `json:"autoRenew,omitempty"`
	// Auto renewal period in months
	AutoRenewPeriod *int32 `json:"autoRenewPeriod,omitempty"`
}

// NewAutoUpdateDomainCommand returns a AutoUpdateDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAutoUpdateDomainCommand() *AutoUpdateDomainCommand {
	this := AutoUpdateDomainCommand{}
	return &this
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetRegistrant() string {
	if o == nil || isNil(o.Registrant) {
		var ret string
		return ret
	}
	return *o.Registrant
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetKeyData() []DomainCommandKeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []DomainCommandKeyData
		return ret
	}
	return o.KeyData
}

// GetDSData returns the DSData field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetDSData() []DomainCommandDSData {
	if o == nil || isNil(o.DSData) {
		var ret []DomainCommandDSData
		return ret
	}
	return o.DSData
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetStatus() []DomainStatus {
	if o == nil || isNil(o.Status) {
		var ret []DomainStatus
		return ret
	}
	return o.Status
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// GetAutoRenewPeriod returns the AutoRenewPeriod field value if set, zero value otherwise.
func (o *AutoUpdateDomainCommand) GetAutoRenewPeriod() int32 {
	if o == nil || isNil(o.AutoRenewPeriod) {
		var ret int32
		return ret
	}
	return *o.AutoRenewPeriod
}

func (o AutoUpdateDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AutoUpdateDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Registrant) {
		toSerialize["registrant"] = o.Registrant
	}
	if !isNil(o.Contacts) {
		toSerialize["contacts"] = o.Contacts
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	if !isNil(o.DSData) {
		toSerialize["dsData"] = o.DSData
	}
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.AutoRenewPeriod) {
		toSerialize["autoRenewPeriod"] = o.AutoRenewPeriod
	}
	return toSerialize, nil
}
