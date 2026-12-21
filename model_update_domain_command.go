// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateDomainCommand Command to update a domain.
type UpdateDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// New registrant handle for the domain
	Registrant *string `json:"registrant,omitempty"`
	// Domain contacts and their role
	Contacts []DomainContact `json:"contacts,omitempty"`
	// List of name servers to use for the domain name, to remove all name servers specify as empty list ([]). If a managed zone exists and the name servers are changed the managed zone is deleted after 7 days. If you want to change the vanity name servers of a zone, make sure the "zone" field is specified.
	NS []string `json:"ns,omitempty"`
	// DNSSEC Key data for domain, to remove all key data records specify as empty list ([])
	KeyData []KeyData `json:"keyData,omitempty"`
	// DNSSEC DS data for domain, the system does not accept new DS data records, this field can only be used to remove DS data records. If a matching key data record is added the corresponding DS data record is automatically removed. To remove all DS data records specify as empty list ([])
	DSData []DSData `json:"dsData,omitempty"`
	// DNS template to use for the domain name, to remove an existing zone without creating a new one omit this field and specify the "ns" field as an empty list ([])
	Zone *UpdateDomainCommandZone `json:"zone,omitempty"`
	// The new auth code for the domain name, if specified as empty string ("") a new random auth code will be generated
	Authcode *string `json:"authcode,omitempty"`
	// New domain statuses, you can only add and remove CLIENT_* statuses, IRTPC_TRANSFER_PROHIBITED can only be removed, other statuses must remain unchanged.
	//
	// _Gateway_ users with the `SET_REGISTRAR_STATUS` permission can add and remove REGISTRAR_* statuses on gateway accounts. Towards the registry these are mapped to CLIENT_* statuses.
	Status []DomainStatus `json:"status,omitempty"`
	// The auto renew setting for the domain name
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// Privacy protect setting
	PrivacyProtect *bool `json:"privacyProtect,omitempty"`
	// Auto renewal period in months. Registry specific values are available in metadata.
	AutoRenewPeriod *int32 `json:"autoRenewPeriod,omitempty"`
	// Indicates for whom you are acting as a designated agent. If a registry does not allow you to be designated agent or interaction with the registrant is still required this parameter is silently ignored. To use this field with any other value then "NONE" the requesting user must have the `DESIGNATED_AGENT` permission.
	DesignatedAgent *ApprovalType `json:"designatedAgent,omitempty"`
}

// NewUpdateDomainCommand returns a UpdateDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateDomainCommand() *UpdateDomainCommand {
	this := UpdateDomainCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *UpdateDomainCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetRegistrant() string {
	if o == nil || isNil(o.Registrant) {
		var ret string
		return ret
	}
	return *o.Registrant
}

// SetRegistrant sets the Registrant field.
func (o *UpdateDomainCommand) SetRegistrant(v string) {
	o.Registrant = &v
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// SetContacts sets the Contacts field.
func (o *UpdateDomainCommand) SetContacts(v []DomainContact) {
	o.Contacts = v
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// SetNS sets the NS field.
func (o *UpdateDomainCommand) SetNS(v []string) {
	o.NS = v
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// SetKeyData sets the KeyData field.
func (o *UpdateDomainCommand) SetKeyData(v []KeyData) {
	o.KeyData = v
}

// GetDSData returns the DSData field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetDSData() []DSData {
	if o == nil || isNil(o.DSData) {
		var ret []DSData
		return ret
	}
	return o.DSData
}

// SetDSData sets the DSData field.
func (o *UpdateDomainCommand) SetDSData(v []DSData) {
	o.DSData = v
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetZone() UpdateDomainCommandZone {
	if o == nil || isNil(o.Zone) {
		var ret UpdateDomainCommandZone
		return ret
	}
	return *o.Zone
}

// SetZone sets the Zone field.
func (o *UpdateDomainCommand) SetZone(v UpdateDomainCommandZone) {
	o.Zone = &v
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// SetAuthcode sets the Authcode field.
func (o *UpdateDomainCommand) SetAuthcode(v string) {
	o.Authcode = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetStatus() []DomainStatus {
	if o == nil || isNil(o.Status) {
		var ret []DomainStatus
		return ret
	}
	return o.Status
}

// SetStatus sets the Status field.
func (o *UpdateDomainCommand) SetStatus(v []DomainStatus) {
	o.Status = v
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// SetAutoRenew sets the AutoRenew field.
func (o *UpdateDomainCommand) SetAutoRenew(v bool) {
	o.AutoRenew = &v
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// SetPrivacyProtect sets the PrivacyProtect field.
func (o *UpdateDomainCommand) SetPrivacyProtect(v bool) {
	o.PrivacyProtect = &v
}

// GetAutoRenewPeriod returns the AutoRenewPeriod field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetAutoRenewPeriod() int32 {
	if o == nil || isNil(o.AutoRenewPeriod) {
		var ret int32
		return ret
	}
	return *o.AutoRenewPeriod
}

// SetAutoRenewPeriod sets the AutoRenewPeriod field.
func (o *UpdateDomainCommand) SetAutoRenewPeriod(v int32) {
	o.AutoRenewPeriod = &v
}

// GetDesignatedAgent returns the DesignatedAgent field value if set, zero value otherwise.
func (o *UpdateDomainCommand) GetDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.DesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.DesignatedAgent
}

// SetDesignatedAgent sets the DesignatedAgent field.
func (o *UpdateDomainCommand) SetDesignatedAgent(v ApprovalType) {
	o.DesignatedAgent = &v
}

func (o UpdateDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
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
	if !isNil(o.Zone) {
		toSerialize["zone"] = o.Zone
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
	if !isNil(o.PrivacyProtect) {
		toSerialize["privacyProtect"] = o.PrivacyProtect
	}
	if !isNil(o.AutoRenewPeriod) {
		toSerialize["autoRenewPeriod"] = o.AutoRenewPeriod
	}
	if !isNil(o.DesignatedAgent) {
		toSerialize["designatedAgent"] = o.DesignatedAgent
	}
	return toSerialize, nil
}
