// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// RegistryAccount A registry account
type RegistryAccount struct {
	// The company name on the accreditation
	Name string `json:"name"`
	// The login name to the registry
	LoginName string `json:"loginName"`
	// Whether or not WDRP or equivalent notifications are enabled
	SendWDRPNotifications bool `json:"sendWdrpNotifications"`
	// Whether or not ERRP or equivalent notifications are enabled
	SendERRPNotifications bool `json:"sendErrpNotifications"`
	// Whether or not the reseller is shown in RDAP responses
	ShowRdapReseller bool `json:"showRdapReseller"`
	// The TLDs activated on this account
	Tlds []string `json:"tlds,omitempty"`
	// IANA ID of the registrar, only for gTLD registries
	IANAID *int32 `json:"ianaId,omitempty"`
	// Identifier of the registrar at the registry, when different from the loginName
	RegistrarIdentifier *string `json:"registrarIdentifier,omitempty"`
	// Signatory of the registrar on restore reports
	RegistrarSignature *string `json:"registrarSignature,omitempty"`
	// Domain to be used for host renaming during auto delete
	RenamedHostDomain *string `json:"renamedHostDomain,omitempty"`
	// The required validation category
	ValidationCategory *string `json:"validationCategory,omitempty"`
	// Whether or not the IRTP-C change of registrant process is active
	RegistrantChangeApprovalRequired bool `json:"registrantChangeApprovalRequired"`
	// Whether or not the IRTP-C 60 day transfer lock after change of registrant is applied
	RegistrantChangeTransferLock bool `json:"registrantChangeTransferLock"`
	// The allowed usage of designated agent
	AllowDesignatedAgent ApprovalType `json:"allowDesignatedAgent"`
	// The customer handle
	Owner string `json:"owner"`
	// The registry
	Registry string `json:"registry"`
}

type _RegistryAccount RegistryAccount

// NewRegistryAccount returns a RegistryAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRegistryAccount(name string, loginName string, sendWdrpNotifications bool, sendErrpNotifications bool, showRdapReseller bool, registrantChangeApprovalRequired bool, registrantChangeTransferLock bool, allowDesignatedAgent ApprovalType, owner string, registry string) *RegistryAccount {
	this := RegistryAccount{}
	this.Name = name
	this.LoginName = loginName
	this.SendWDRPNotifications = sendWdrpNotifications
	this.SendERRPNotifications = sendErrpNotifications
	this.ShowRdapReseller = showRdapReseller
	this.RegistrantChangeApprovalRequired = registrantChangeApprovalRequired
	this.RegistrantChangeTransferLock = registrantChangeTransferLock
	this.AllowDesignatedAgent = allowDesignatedAgent
	this.Owner = owner
	this.Registry = registry
	return &this
}

// GetName returns the Name field value
func (o *RegistryAccount) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetLoginName returns the LoginName field value
func (o *RegistryAccount) GetLoginName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LoginName
}

// GetSendWDRPNotifications returns the SendWDRPNotifications field value
func (o *RegistryAccount) GetSendWDRPNotifications() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.SendWDRPNotifications
}

// GetSendERRPNotifications returns the SendERRPNotifications field value
func (o *RegistryAccount) GetSendERRPNotifications() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.SendERRPNotifications
}

// GetShowRdapReseller returns the ShowRdapReseller field value
func (o *RegistryAccount) GetShowRdapReseller() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.ShowRdapReseller
}

// GetTlds returns the Tlds field value if set, zero value otherwise.
func (o *RegistryAccount) GetTlds() []string {
	if o == nil || isNil(o.Tlds) {
		var ret []string
		return ret
	}
	return o.Tlds
}

// GetIANAID returns the IANAID field value if set, zero value otherwise.
func (o *RegistryAccount) GetIANAID() int32 {
	if o == nil || isNil(o.IANAID) {
		var ret int32
		return ret
	}
	return *o.IANAID
}

// GetRegistrarIdentifier returns the RegistrarIdentifier field value if set, zero value otherwise.
func (o *RegistryAccount) GetRegistrarIdentifier() string {
	if o == nil || isNil(o.RegistrarIdentifier) {
		var ret string
		return ret
	}
	return *o.RegistrarIdentifier
}

// GetRegistrarSignature returns the RegistrarSignature field value if set, zero value otherwise.
func (o *RegistryAccount) GetRegistrarSignature() string {
	if o == nil || isNil(o.RegistrarSignature) {
		var ret string
		return ret
	}
	return *o.RegistrarSignature
}

// GetRenamedHostDomain returns the RenamedHostDomain field value if set, zero value otherwise.
func (o *RegistryAccount) GetRenamedHostDomain() string {
	if o == nil || isNil(o.RenamedHostDomain) {
		var ret string
		return ret
	}
	return *o.RenamedHostDomain
}

// GetValidationCategory returns the ValidationCategory field value if set, zero value otherwise.
func (o *RegistryAccount) GetValidationCategory() string {
	if o == nil || isNil(o.ValidationCategory) {
		var ret string
		return ret
	}
	return *o.ValidationCategory
}

// GetRegistrantChangeApprovalRequired returns the RegistrantChangeApprovalRequired field value
func (o *RegistryAccount) GetRegistrantChangeApprovalRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.RegistrantChangeApprovalRequired
}

// GetRegistrantChangeTransferLock returns the RegistrantChangeTransferLock field value
func (o *RegistryAccount) GetRegistrantChangeTransferLock() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.RegistrantChangeTransferLock
}

// GetAllowDesignatedAgent returns the AllowDesignatedAgent field value
func (o *RegistryAccount) GetAllowDesignatedAgent() ApprovalType {
	if o == nil {
		var ret ApprovalType
		return ret
	}

	return o.AllowDesignatedAgent
}

// GetOwner returns the Owner field value
func (o *RegistryAccount) GetOwner() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Owner
}

// GetRegistry returns the Registry field value
func (o *RegistryAccount) GetRegistry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registry
}

func (o RegistryAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RegistryAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["loginName"] = o.LoginName
	toSerialize["sendWdrpNotifications"] = o.SendWDRPNotifications
	toSerialize["sendErrpNotifications"] = o.SendERRPNotifications
	toSerialize["showRdapReseller"] = o.ShowRdapReseller
	if !isNil(o.Tlds) {
		toSerialize["tlds"] = o.Tlds
	}
	if !isNil(o.IANAID) {
		toSerialize["ianaId"] = o.IANAID
	}
	if !isNil(o.RegistrarIdentifier) {
		toSerialize["registrarIdentifier"] = o.RegistrarIdentifier
	}
	if !isNil(o.RegistrarSignature) {
		toSerialize["registrarSignature"] = o.RegistrarSignature
	}
	if !isNil(o.RenamedHostDomain) {
		toSerialize["renamedHostDomain"] = o.RenamedHostDomain
	}
	if !isNil(o.ValidationCategory) {
		toSerialize["validationCategory"] = o.ValidationCategory
	}
	toSerialize["registrantChangeApprovalRequired"] = o.RegistrantChangeApprovalRequired
	toSerialize["registrantChangeTransferLock"] = o.RegistrantChangeTransferLock
	toSerialize["allowDesignatedAgent"] = o.AllowDesignatedAgent
	toSerialize["owner"] = o.Owner
	toSerialize["registry"] = o.Registry
	return toSerialize, nil
}

func (o *RegistryAccount) UnmarshalJSON(data []byte) (err error) {
	varRegistryAccount := _RegistryAccount{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varRegistryAccount)

	if err != nil {
		return err
	}

	*o = RegistryAccount(varRegistryAccount)

	return err
}
