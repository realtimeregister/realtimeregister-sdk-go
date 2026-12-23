// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// RegistryAccountCondition is a condition of listRegistryAccounts, what RegistryAccountFilter builds.
type RegistryAccountCondition = Filter[rtrRegistryAccountCondition]

// rtrRegistryAccountCondition marks what belongs to listRegistryAccounts.
type rtrRegistryAccountCondition struct{}

// RegistryAccountFilter is the typed filter of listRegistryAccounts: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a RegistryAccountFilter. Field is the text handle
// for a name only known as text.
var RegistryAccountFilter = struct {
	// Registry is `registry`, a string. The listing can also order by it.
	Registry TextField[rtrRegistryAccountCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrRegistryAccountCondition]
	// LoginName is `loginName`, a string. The listing can also order by it.
	LoginName TextField[rtrRegistryAccountCondition]
	// SendWDRPNotifications is `sendWdrpNotifications`, a boolean. The listing can also order by it.
	SendWDRPNotifications BooleanField[rtrRegistryAccountCondition]
	// SendERRPNotifications is `sendErrpNotifications`, a boolean. The listing can also order by it.
	SendERRPNotifications BooleanField[rtrRegistryAccountCondition]
	// ShowRdapReseller is `showRdapReseller`, a boolean. The listing can also order by it.
	ShowRdapReseller BooleanField[rtrRegistryAccountCondition]
	// IANAID is `ianaId`, an integer. The listing can also order by it.
	IANAID NumberField[int32, rtrRegistryAccountCondition]
	// RegistrarIdentifier is `registrarIdentifier`, a string. The listing can also order by it.
	RegistrarIdentifier TextField[rtrRegistryAccountCondition]
	// RegistrarSignature is `registrarSignature`, a string. The listing can also order by it.
	RegistrarSignature TextField[rtrRegistryAccountCondition]
	// RenamedHostDomain is `renamedHostDomain`, a string. The listing can also order by it.
	RenamedHostDomain TextField[rtrRegistryAccountCondition]
	// ValidationCategory is `validationCategory`, a string. The listing can also order by it.
	ValidationCategory TextField[rtrRegistryAccountCondition]
	// RegistrantChangeApprovalRequired is `registrantChangeApprovalRequired`, a boolean. The listing can also order by it.
	RegistrantChangeApprovalRequired BooleanField[rtrRegistryAccountCondition]
	// RegistrantChangeTransferLock is `registrantChangeTransferLock`, a boolean. The listing can also order by it.
	RegistrantChangeTransferLock BooleanField[rtrRegistryAccountCondition]
	// AllowDesignatedAgent is `allowDesignatedAgent`, an enum value. The listing can also order by it.
	AllowDesignatedAgent EnumField[ApprovalType, rtrRegistryAccountCondition]
	// Owner is `owner`, a string. The listing can also order by it.
	Owner TextField[rtrRegistryAccountCondition]
	// Tlds is `tlds`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Tlds TextField[rtrRegistryAccountCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrRegistryAccountCondition]
}{
	Registry:                         TextField[rtrRegistryAccountCondition]{field: "registry"},
	Name:                             TextField[rtrRegistryAccountCondition]{field: "name"},
	LoginName:                        TextField[rtrRegistryAccountCondition]{field: "loginName"},
	SendWDRPNotifications:            BooleanField[rtrRegistryAccountCondition]{field: "sendWdrpNotifications"},
	SendERRPNotifications:            BooleanField[rtrRegistryAccountCondition]{field: "sendErrpNotifications"},
	ShowRdapReseller:                 BooleanField[rtrRegistryAccountCondition]{field: "showRdapReseller"},
	IANAID:                           NumberField[int32, rtrRegistryAccountCondition]{field: "ianaId"},
	RegistrarIdentifier:              TextField[rtrRegistryAccountCondition]{field: "registrarIdentifier"},
	RegistrarSignature:               TextField[rtrRegistryAccountCondition]{field: "registrarSignature"},
	RenamedHostDomain:                TextField[rtrRegistryAccountCondition]{field: "renamedHostDomain"},
	ValidationCategory:               TextField[rtrRegistryAccountCondition]{field: "validationCategory"},
	RegistrantChangeApprovalRequired: BooleanField[rtrRegistryAccountCondition]{field: "registrantChangeApprovalRequired"},
	RegistrantChangeTransferLock:     BooleanField[rtrRegistryAccountCondition]{field: "registrantChangeTransferLock"},
	AllowDesignatedAgent:             EnumField[ApprovalType, rtrRegistryAccountCondition]{field: "allowDesignatedAgent"},
	Owner:                            TextField[rtrRegistryAccountCondition]{field: "owner"},
	Tlds:                             TextField[rtrRegistryAccountCondition]{field: "tlds"},
	Field:                            rtrFilterField[rtrRegistryAccountCondition],
}
