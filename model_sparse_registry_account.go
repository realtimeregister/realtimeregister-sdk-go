// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseRegistryAccount A registry account
//
// The shape a `fields` selection answers with: RegistryAccount with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full RegistryAccount and its guarantees back.
type SparseRegistryAccount struct {
	// The company name on the accreditation
	Name *string `json:"name,omitempty"`
	// The login name to the registry
	LoginName *string `json:"loginName,omitempty"`
	// Whether or not WDRP or equivalent notifications are enabled
	SendWDRPNotifications *bool `json:"sendWdrpNotifications,omitempty"`
	// Whether or not ERRP or equivalent notifications are enabled
	SendERRPNotifications *bool `json:"sendErrpNotifications,omitempty"`
	// Whether or not the reseller is shown in RDAP responses
	ShowRdapReseller *bool `json:"showRdapReseller,omitempty"`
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
	RegistrantChangeApprovalRequired *bool `json:"registrantChangeApprovalRequired,omitempty"`
	// Whether or not the IRTP-C 60 day transfer lock after change of registrant is applied
	RegistrantChangeTransferLock *bool `json:"registrantChangeTransferLock,omitempty"`
	// The allowed usage of designated agent
	AllowDesignatedAgent *ApprovalType `json:"allowDesignatedAgent,omitempty"`
	// The customer handle
	Owner *string `json:"owner,omitempty"`
	// The registry
	Registry *string `json:"registry,omitempty"`
}

// NewSparseRegistryAccount returns a SparseRegistryAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseRegistryAccount() *SparseRegistryAccount {
	this := SparseRegistryAccount{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetLoginName returns the LoginName field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetLoginName() string {
	if o == nil || isNil(o.LoginName) {
		var ret string
		return ret
	}
	return *o.LoginName
}

// GetSendWDRPNotifications returns the SendWDRPNotifications field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetSendWDRPNotifications() bool {
	if o == nil || isNil(o.SendWDRPNotifications) {
		var ret bool
		return ret
	}
	return *o.SendWDRPNotifications
}

// GetSendERRPNotifications returns the SendERRPNotifications field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetSendERRPNotifications() bool {
	if o == nil || isNil(o.SendERRPNotifications) {
		var ret bool
		return ret
	}
	return *o.SendERRPNotifications
}

// GetShowRdapReseller returns the ShowRdapReseller field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetShowRdapReseller() bool {
	if o == nil || isNil(o.ShowRdapReseller) {
		var ret bool
		return ret
	}
	return *o.ShowRdapReseller
}

// GetTlds returns the Tlds field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetTlds() []string {
	if o == nil || isNil(o.Tlds) {
		var ret []string
		return ret
	}
	return o.Tlds
}

// GetIANAID returns the IANAID field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetIANAID() int32 {
	if o == nil || isNil(o.IANAID) {
		var ret int32
		return ret
	}
	return *o.IANAID
}

// GetRegistrarIdentifier returns the RegistrarIdentifier field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRegistrarIdentifier() string {
	if o == nil || isNil(o.RegistrarIdentifier) {
		var ret string
		return ret
	}
	return *o.RegistrarIdentifier
}

// GetRegistrarSignature returns the RegistrarSignature field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRegistrarSignature() string {
	if o == nil || isNil(o.RegistrarSignature) {
		var ret string
		return ret
	}
	return *o.RegistrarSignature
}

// GetRenamedHostDomain returns the RenamedHostDomain field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRenamedHostDomain() string {
	if o == nil || isNil(o.RenamedHostDomain) {
		var ret string
		return ret
	}
	return *o.RenamedHostDomain
}

// GetValidationCategory returns the ValidationCategory field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetValidationCategory() string {
	if o == nil || isNil(o.ValidationCategory) {
		var ret string
		return ret
	}
	return *o.ValidationCategory
}

// GetRegistrantChangeApprovalRequired returns the RegistrantChangeApprovalRequired field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRegistrantChangeApprovalRequired() bool {
	if o == nil || isNil(o.RegistrantChangeApprovalRequired) {
		var ret bool
		return ret
	}
	return *o.RegistrantChangeApprovalRequired
}

// GetRegistrantChangeTransferLock returns the RegistrantChangeTransferLock field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRegistrantChangeTransferLock() bool {
	if o == nil || isNil(o.RegistrantChangeTransferLock) {
		var ret bool
		return ret
	}
	return *o.RegistrantChangeTransferLock
}

// GetAllowDesignatedAgent returns the AllowDesignatedAgent field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetAllowDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.AllowDesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.AllowDesignatedAgent
}

// GetOwner returns the Owner field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetOwner() string {
	if o == nil || isNil(o.Owner) {
		var ret string
		return ret
	}
	return *o.Owner
}

// GetRegistry returns the Registry field value if set, zero value otherwise.
func (o *SparseRegistryAccount) GetRegistry() string {
	if o == nil || isNil(o.Registry) {
		var ret string
		return ret
	}
	return *o.Registry
}

func (o SparseRegistryAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseRegistryAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.LoginName) {
		toSerialize["loginName"] = o.LoginName
	}
	if !isNil(o.SendWDRPNotifications) {
		toSerialize["sendWdrpNotifications"] = o.SendWDRPNotifications
	}
	if !isNil(o.SendERRPNotifications) {
		toSerialize["sendErrpNotifications"] = o.SendERRPNotifications
	}
	if !isNil(o.ShowRdapReseller) {
		toSerialize["showRdapReseller"] = o.ShowRdapReseller
	}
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
	if !isNil(o.RegistrantChangeApprovalRequired) {
		toSerialize["registrantChangeApprovalRequired"] = o.RegistrantChangeApprovalRequired
	}
	if !isNil(o.RegistrantChangeTransferLock) {
		toSerialize["registrantChangeTransferLock"] = o.RegistrantChangeTransferLock
	}
	if !isNil(o.AllowDesignatedAgent) {
		toSerialize["allowDesignatedAgent"] = o.AllowDesignatedAgent
	}
	if !isNil(o.Owner) {
		toSerialize["owner"] = o.Owner
	}
	if !isNil(o.Registry) {
		toSerialize["registry"] = o.Registry
	}
	return toSerialize, nil
}
