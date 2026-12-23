// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrRegistryAccountFields marks the values of RegistryAccountFields, so that they fit no other selection.
type rtrRegistryAccountFields struct{}

// RegistryAccountFieldValue is one name a selection of RegistryAccount can make, what RegistryAccountFields holds.
type RegistryAccountFieldValue = Field[rtrRegistryAccountFields]

// RegistryAccountFields is what a Fields selection of RegistryAccount can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a RegistryAccountFields.
var RegistryAccountFields = struct {
	Name                             RegistryAccountFieldValue
	LoginName                        RegistryAccountFieldValue
	SendWDRPNotifications            RegistryAccountFieldValue
	SendERRPNotifications            RegistryAccountFieldValue
	ShowRdapReseller                 RegistryAccountFieldValue
	Tlds                             RegistryAccountFieldValue
	IANAID                           RegistryAccountFieldValue
	RegistrarIdentifier              RegistryAccountFieldValue
	RegistrarSignature               RegistryAccountFieldValue
	RenamedHostDomain                RegistryAccountFieldValue
	ValidationCategory               RegistryAccountFieldValue
	RegistrantChangeApprovalRequired RegistryAccountFieldValue
	RegistrantChangeTransferLock     RegistryAccountFieldValue
	AllowDesignatedAgent             RegistryAccountFieldValue
	Owner                            RegistryAccountFieldValue
	Registry                         RegistryAccountFieldValue
	// FromText is a name only known as text.
	FromText func(text string) RegistryAccountFieldValue
}{
	Name:                             RegistryAccountFieldValue{value: "name"},
	LoginName:                        RegistryAccountFieldValue{value: "loginName"},
	SendWDRPNotifications:            RegistryAccountFieldValue{value: "sendWdrpNotifications"},
	SendERRPNotifications:            RegistryAccountFieldValue{value: "sendErrpNotifications"},
	ShowRdapReseller:                 RegistryAccountFieldValue{value: "showRdapReseller"},
	Tlds:                             RegistryAccountFieldValue{value: "tlds"},
	IANAID:                           RegistryAccountFieldValue{value: "ianaId"},
	RegistrarIdentifier:              RegistryAccountFieldValue{value: "registrarIdentifier"},
	RegistrarSignature:               RegistryAccountFieldValue{value: "registrarSignature"},
	RenamedHostDomain:                RegistryAccountFieldValue{value: "renamedHostDomain"},
	ValidationCategory:               RegistryAccountFieldValue{value: "validationCategory"},
	RegistrantChangeApprovalRequired: RegistryAccountFieldValue{value: "registrantChangeApprovalRequired"},
	RegistrantChangeTransferLock:     RegistryAccountFieldValue{value: "registrantChangeTransferLock"},
	AllowDesignatedAgent:             RegistryAccountFieldValue{value: "allowDesignatedAgent"},
	Owner:                            RegistryAccountFieldValue{value: "owner"},
	Registry:                         RegistryAccountFieldValue{value: "registry"},
	FromText:                         rtrFieldText[rtrRegistryAccountFields],
}
