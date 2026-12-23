// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// RegistryAccountOrderValue is one value listRegistryAccounts sorts on, what RegistryAccountOrder holds.
type RegistryAccountOrderValue = Order[rtrRegistryAccountCondition]

// RegistryAccountOrder is how listRegistryAccounts can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a RegistryAccountOrder.
var RegistryAccountOrder = struct {
	// Registry: By registry, ascending.
	Registry RegistryAccountOrderValue
	// RegistryDesc: By registry, descending.
	RegistryDesc RegistryAccountOrderValue
	// Name: By name, ascending.
	Name RegistryAccountOrderValue
	// NameDesc: By name, descending.
	NameDesc RegistryAccountOrderValue
	// LoginName: By loginName, ascending.
	LoginName RegistryAccountOrderValue
	// LoginNameDesc: By loginName, descending.
	LoginNameDesc RegistryAccountOrderValue
	// SendWDRPNotifications: By sendWdrpNotifications, ascending.
	SendWDRPNotifications RegistryAccountOrderValue
	// SendWDRPNotificationsDesc: By sendWdrpNotifications, descending.
	SendWDRPNotificationsDesc RegistryAccountOrderValue
	// SendERRPNotifications: By sendErrpNotifications, ascending.
	SendERRPNotifications RegistryAccountOrderValue
	// SendERRPNotificationsDesc: By sendErrpNotifications, descending.
	SendERRPNotificationsDesc RegistryAccountOrderValue
	// ShowRdapReseller: By showRdapReseller, ascending.
	ShowRdapReseller RegistryAccountOrderValue
	// ShowRdapResellerDesc: By showRdapReseller, descending.
	ShowRdapResellerDesc RegistryAccountOrderValue
	// IANAID: By ianaId, ascending.
	IANAID RegistryAccountOrderValue
	// IANAIDDesc: By ianaId, descending.
	IANAIDDesc RegistryAccountOrderValue
	// RegistrarIdentifier: By registrarIdentifier, ascending.
	RegistrarIdentifier RegistryAccountOrderValue
	// RegistrarIdentifierDesc: By registrarIdentifier, descending.
	RegistrarIdentifierDesc RegistryAccountOrderValue
	// RegistrarSignature: By registrarSignature, ascending.
	RegistrarSignature RegistryAccountOrderValue
	// RegistrarSignatureDesc: By registrarSignature, descending.
	RegistrarSignatureDesc RegistryAccountOrderValue
	// RenamedHostDomain: By renamedHostDomain, ascending.
	RenamedHostDomain RegistryAccountOrderValue
	// RenamedHostDomainDesc: By renamedHostDomain, descending.
	RenamedHostDomainDesc RegistryAccountOrderValue
	// ValidationCategory: By validationCategory, ascending.
	ValidationCategory RegistryAccountOrderValue
	// ValidationCategoryDesc: By validationCategory, descending.
	ValidationCategoryDesc RegistryAccountOrderValue
	// RegistrantChangeApprovalRequired: By registrantChangeApprovalRequired, ascending.
	RegistrantChangeApprovalRequired RegistryAccountOrderValue
	// RegistrantChangeApprovalRequiredDesc: By registrantChangeApprovalRequired, descending.
	RegistrantChangeApprovalRequiredDesc RegistryAccountOrderValue
	// RegistrantChangeTransferLock: By registrantChangeTransferLock, ascending.
	RegistrantChangeTransferLock RegistryAccountOrderValue
	// RegistrantChangeTransferLockDesc: By registrantChangeTransferLock, descending.
	RegistrantChangeTransferLockDesc RegistryAccountOrderValue
	// AllowDesignatedAgent: By allowDesignatedAgent, ascending.
	AllowDesignatedAgent RegistryAccountOrderValue
	// AllowDesignatedAgentDesc: By allowDesignatedAgent, descending.
	AllowDesignatedAgentDesc RegistryAccountOrderValue
	// Owner: By owner, ascending.
	Owner RegistryAccountOrderValue
	// OwnerDesc: By owner, descending.
	OwnerDesc RegistryAccountOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) RegistryAccountOrderValue
}{
	Registry:                             RegistryAccountOrderValue{value: "registry"},
	RegistryDesc:                         RegistryAccountOrderValue{value: "-registry"},
	Name:                                 RegistryAccountOrderValue{value: "name"},
	NameDesc:                             RegistryAccountOrderValue{value: "-name"},
	LoginName:                            RegistryAccountOrderValue{value: "loginName"},
	LoginNameDesc:                        RegistryAccountOrderValue{value: "-loginName"},
	SendWDRPNotifications:                RegistryAccountOrderValue{value: "sendWdrpNotifications"},
	SendWDRPNotificationsDesc:            RegistryAccountOrderValue{value: "-sendWdrpNotifications"},
	SendERRPNotifications:                RegistryAccountOrderValue{value: "sendErrpNotifications"},
	SendERRPNotificationsDesc:            RegistryAccountOrderValue{value: "-sendErrpNotifications"},
	ShowRdapReseller:                     RegistryAccountOrderValue{value: "showRdapReseller"},
	ShowRdapResellerDesc:                 RegistryAccountOrderValue{value: "-showRdapReseller"},
	IANAID:                               RegistryAccountOrderValue{value: "ianaId"},
	IANAIDDesc:                           RegistryAccountOrderValue{value: "-ianaId"},
	RegistrarIdentifier:                  RegistryAccountOrderValue{value: "registrarIdentifier"},
	RegistrarIdentifierDesc:              RegistryAccountOrderValue{value: "-registrarIdentifier"},
	RegistrarSignature:                   RegistryAccountOrderValue{value: "registrarSignature"},
	RegistrarSignatureDesc:               RegistryAccountOrderValue{value: "-registrarSignature"},
	RenamedHostDomain:                    RegistryAccountOrderValue{value: "renamedHostDomain"},
	RenamedHostDomainDesc:                RegistryAccountOrderValue{value: "-renamedHostDomain"},
	ValidationCategory:                   RegistryAccountOrderValue{value: "validationCategory"},
	ValidationCategoryDesc:               RegistryAccountOrderValue{value: "-validationCategory"},
	RegistrantChangeApprovalRequired:     RegistryAccountOrderValue{value: "registrantChangeApprovalRequired"},
	RegistrantChangeApprovalRequiredDesc: RegistryAccountOrderValue{value: "-registrantChangeApprovalRequired"},
	RegistrantChangeTransferLock:         RegistryAccountOrderValue{value: "registrantChangeTransferLock"},
	RegistrantChangeTransferLockDesc:     RegistryAccountOrderValue{value: "-registrantChangeTransferLock"},
	AllowDesignatedAgent:                 RegistryAccountOrderValue{value: "allowDesignatedAgent"},
	AllowDesignatedAgentDesc:             RegistryAccountOrderValue{value: "-allowDesignatedAgent"},
	Owner:                                RegistryAccountOrderValue{value: "owner"},
	OwnerDesc:                            RegistryAccountOrderValue{value: "-owner"},
	FromText:                             rtrOrderText[rtrRegistryAccountCondition],
}
