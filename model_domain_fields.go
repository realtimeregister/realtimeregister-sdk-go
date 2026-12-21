// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrDomainFields marks the values of DomainFields, so that they fit no other selection.
type rtrDomainFields struct{}

// DomainFieldValue is one name a selection of Domain can make, what DomainFields holds.
type DomainFieldValue = Field[rtrDomainFields]

// DomainFields is what a Fields selection of Domain can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a DomainFields.
var DomainFields = struct {
	DomainName               DomainFieldValue
	Contacts                 DomainFieldValue
	KeyData                  DomainFieldValue
	DSData                   DomainFieldValue
	Roid                     DomainFieldValue
	Status                   DomainFieldValue
	Authcode                 DomainFieldValue
	CreatedDate              DomainFieldValue
	LastWDRPNotificationDate DomainFieldValue
	LastERRPNotificationDate DomainFieldValue
	UpdatedDate              DomainFieldValue
	ExpiryDate               DomainFieldValue
	LanguageCode             DomainFieldValue
	AutoRenew                DomainFieldValue
	PrivacyContactID         DomainFieldValue
	AutoRenewPeriod          DomainFieldValue
	PremiumCategory          DomainFieldValue
	Zone                     DomainFieldValue
	Registrant               DomainFieldValue
	NS                       DomainFieldValue
	ChildHosts               DomainFieldValue
	RegistryAccount          DomainFieldValue
	Registry                 DomainFieldValue
	Customer                 DomainFieldValue
	PrivacyProtect           DomainFieldValue
	Premium                  DomainFieldValue
	Gateway                  DomainFieldValue
	// FromText is a name only known as text.
	FromText func(text string) DomainFieldValue
}{
	DomainName:               DomainFieldValue{value: "domainName"},
	Contacts:                 DomainFieldValue{value: "contacts"},
	KeyData:                  DomainFieldValue{value: "keyData"},
	DSData:                   DomainFieldValue{value: "dsData"},
	Roid:                     DomainFieldValue{value: "roid"},
	Status:                   DomainFieldValue{value: "status"},
	Authcode:                 DomainFieldValue{value: "authcode"},
	CreatedDate:              DomainFieldValue{value: "createdDate"},
	LastWDRPNotificationDate: DomainFieldValue{value: "lastWdrpNotificationDate"},
	LastERRPNotificationDate: DomainFieldValue{value: "lastErrpNotificationDate"},
	UpdatedDate:              DomainFieldValue{value: "updatedDate"},
	ExpiryDate:               DomainFieldValue{value: "expiryDate"},
	LanguageCode:             DomainFieldValue{value: "languageCode"},
	AutoRenew:                DomainFieldValue{value: "autoRenew"},
	PrivacyContactID:         DomainFieldValue{value: "privacyContactId"},
	AutoRenewPeriod:          DomainFieldValue{value: "autoRenewPeriod"},
	PremiumCategory:          DomainFieldValue{value: "premiumCategory"},
	Zone:                     DomainFieldValue{value: "zone"},
	Registrant:               DomainFieldValue{value: "registrant"},
	NS:                       DomainFieldValue{value: "ns"},
	ChildHosts:               DomainFieldValue{value: "childHosts"},
	RegistryAccount:          DomainFieldValue{value: "registryAccount"},
	Registry:                 DomainFieldValue{value: "registry"},
	Customer:                 DomainFieldValue{value: "customer"},
	PrivacyProtect:           DomainFieldValue{value: "privacyProtect"},
	Premium:                  DomainFieldValue{value: "premium"},
	Gateway:                  DomainFieldValue{value: "gateway"},
	FromText:                 rtrFieldText[rtrDomainFields],
}
