// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DomainCondition is a condition of listDomains, what DomainFilter builds.
type DomainCondition = Filter[rtrDomainCondition]

// rtrDomainCondition marks what belongs to listDomains.
type rtrDomainCondition struct{}

// DomainFilter is the typed filter of listDomains: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a DomainFilter. Field is the text handle
// for a name only known as text.
var DomainFilter = struct {
	// DomainName is `domainName`, a string. The listing can also order by it.
	DomainName TextField[rtrDomainCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrDomainCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrDomainCondition]
	// ExpiryDate is `expiryDate`, a timestamp. The listing can also order by it.
	ExpiryDate TimeField[rtrDomainCondition]
	// Registrant is `registrant`, a string. The listing can also order by it.
	Registrant TextField[rtrDomainCondition]
	// Brand is `brand`, a string. The listing can also order by it.
	Brand TextField[rtrDomainCondition]
	// AutoRenew is `autoRenew`, a boolean. The listing can also order by it.
	AutoRenew BooleanField[rtrDomainCondition]
	// ChildHosts is `childHosts`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	ChildHosts TextField[rtrDomainCondition]
	// LanguageCode is `languageCode`, a string. The listing can also order by it.
	LanguageCode TextField[rtrDomainCondition]
	// NS is `ns`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	NS TextField[rtrDomainCondition]
	// PublicKey is `publicKey`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	PublicKey TextField[rtrDomainCondition]
	// Status is `status`, a list of values, each an enum value. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Status EnumField[DomainStatus, rtrDomainCondition]
	// Admin is `admin`, a string.
	Admin TextField[rtrDomainCondition]
	// Billing is `billing`, a string.
	Billing TextField[rtrDomainCondition]
	// Tech is `tech`, a string.
	Tech TextField[rtrDomainCondition]
	// DNSSec is `dnsSec`, a boolean.
	DNSSec BooleanField[rtrDomainCondition]
	// PrivacyProtect is `privacyProtect`, a boolean.
	PrivacyProtect BooleanField[rtrDomainCondition]
	// Premium is `premium`, a boolean.
	Premium BooleanField[rtrDomainCondition]
	// Gateway is `gateway`, a boolean.
	Gateway BooleanField[rtrDomainCondition]
	// TLD is `tld`, a string. The listing can also order by it.
	TLD TextField[rtrDomainCondition]
	// Sld is `sld`, a string. The listing can also order by it.
	Sld TextField[rtrDomainCondition]
	// AutoRenewPeriod is `autoRenewPeriod`, an integer.
	AutoRenewPeriod NumberField[int32, rtrDomainCondition]
	// RegistryAccount is `registryAccount`, a string. The listing can also order by it.
	RegistryAccount TextField[rtrDomainCondition]
	// Registry is `registry`, a string. The listing can also order by it.
	Registry TextField[rtrDomainCondition]
	// Zone is `zone`, an enum value. The listing can also order by it.
	Zone EnumField[DNSService, rtrDomainCondition]
	// Template is `template`, a string. The listing can also order by it.
	Template TextField[rtrDomainCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrDomainCondition]
}{
	DomainName:      TextField[rtrDomainCondition]{field: "domainName"},
	CreatedDate:     TimeField[rtrDomainCondition]{field: "createdDate"},
	UpdatedDate:     TimeField[rtrDomainCondition]{field: "updatedDate"},
	ExpiryDate:      TimeField[rtrDomainCondition]{field: "expiryDate"},
	Registrant:      TextField[rtrDomainCondition]{field: "registrant"},
	Brand:           TextField[rtrDomainCondition]{field: "brand"},
	AutoRenew:       BooleanField[rtrDomainCondition]{field: "autoRenew"},
	ChildHosts:      TextField[rtrDomainCondition]{field: "childHosts"},
	LanguageCode:    TextField[rtrDomainCondition]{field: "languageCode"},
	NS:              TextField[rtrDomainCondition]{field: "ns"},
	PublicKey:       TextField[rtrDomainCondition]{field: "publicKey"},
	Status:          EnumField[DomainStatus, rtrDomainCondition]{field: "status"},
	Admin:           TextField[rtrDomainCondition]{field: "admin"},
	Billing:         TextField[rtrDomainCondition]{field: "billing"},
	Tech:            TextField[rtrDomainCondition]{field: "tech"},
	DNSSec:          BooleanField[rtrDomainCondition]{field: "dnsSec"},
	PrivacyProtect:  BooleanField[rtrDomainCondition]{field: "privacyProtect"},
	Premium:         BooleanField[rtrDomainCondition]{field: "premium"},
	Gateway:         BooleanField[rtrDomainCondition]{field: "gateway"},
	TLD:             TextField[rtrDomainCondition]{field: "tld"},
	Sld:             TextField[rtrDomainCondition]{field: "sld"},
	AutoRenewPeriod: NumberField[int32, rtrDomainCondition]{field: "autoRenewPeriod"},
	RegistryAccount: TextField[rtrDomainCondition]{field: "registryAccount"},
	Registry:        TextField[rtrDomainCondition]{field: "registry"},
	Zone:            EnumField[DNSService, rtrDomainCondition]{field: "zone"},
	Template:        TextField[rtrDomainCondition]{field: "template"},
	Field:           rtrFilterField[rtrDomainCondition],
}
