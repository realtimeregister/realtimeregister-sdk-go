// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DomainOrderValue is one value listDomains sorts on, what DomainOrder holds.
type DomainOrderValue = Order[rtrDomainCondition]

// DomainOrder is how listDomains can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a DomainOrder.
var DomainOrder = struct {
	// DomainName: By domainName, ascending.
	DomainName DomainOrderValue
	// DomainNameDesc: By domainName, descending.
	DomainNameDesc DomainOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate DomainOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc DomainOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate DomainOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc DomainOrderValue
	// ExpiryDate: By expiryDate, ascending.
	ExpiryDate DomainOrderValue
	// ExpiryDateDesc: By expiryDate, descending.
	ExpiryDateDesc DomainOrderValue
	// Registrant: By registrant, ascending.
	Registrant DomainOrderValue
	// RegistrantDesc: By registrant, descending.
	RegistrantDesc DomainOrderValue
	// Brand: By brand, ascending.
	Brand DomainOrderValue
	// BrandDesc: By brand, descending.
	BrandDesc DomainOrderValue
	// AutoRenew: By autoRenew, ascending.
	AutoRenew DomainOrderValue
	// AutoRenewDesc: By autoRenew, descending.
	AutoRenewDesc DomainOrderValue
	// LanguageCode: By languageCode, ascending.
	LanguageCode DomainOrderValue
	// LanguageCodeDesc: By languageCode, descending.
	LanguageCodeDesc DomainOrderValue
	// TLD: By tld, ascending.
	TLD DomainOrderValue
	// TLDDesc: By tld, descending.
	TLDDesc DomainOrderValue
	// Sld: By sld, ascending.
	Sld DomainOrderValue
	// SldDesc: By sld, descending.
	SldDesc DomainOrderValue
	// RegistryAccount: By registryAccount, ascending.
	RegistryAccount DomainOrderValue
	// RegistryAccountDesc: By registryAccount, descending.
	RegistryAccountDesc DomainOrderValue
	// Registry: By registry, ascending.
	Registry DomainOrderValue
	// RegistryDesc: By registry, descending.
	RegistryDesc DomainOrderValue
	// Zone: By zone, ascending.
	Zone DomainOrderValue
	// ZoneDesc: By zone, descending.
	ZoneDesc DomainOrderValue
	// Template: By template, ascending.
	Template DomainOrderValue
	// TemplateDesc: By template, descending.
	TemplateDesc DomainOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) DomainOrderValue
}{
	DomainName:          DomainOrderValue{value: "domainName"},
	DomainNameDesc:      DomainOrderValue{value: "-domainName"},
	CreatedDate:         DomainOrderValue{value: "createdDate"},
	CreatedDateDesc:     DomainOrderValue{value: "-createdDate"},
	UpdatedDate:         DomainOrderValue{value: "updatedDate"},
	UpdatedDateDesc:     DomainOrderValue{value: "-updatedDate"},
	ExpiryDate:          DomainOrderValue{value: "expiryDate"},
	ExpiryDateDesc:      DomainOrderValue{value: "-expiryDate"},
	Registrant:          DomainOrderValue{value: "registrant"},
	RegistrantDesc:      DomainOrderValue{value: "-registrant"},
	Brand:               DomainOrderValue{value: "brand"},
	BrandDesc:           DomainOrderValue{value: "-brand"},
	AutoRenew:           DomainOrderValue{value: "autoRenew"},
	AutoRenewDesc:       DomainOrderValue{value: "-autoRenew"},
	LanguageCode:        DomainOrderValue{value: "languageCode"},
	LanguageCodeDesc:    DomainOrderValue{value: "-languageCode"},
	TLD:                 DomainOrderValue{value: "tld"},
	TLDDesc:             DomainOrderValue{value: "-tld"},
	Sld:                 DomainOrderValue{value: "sld"},
	SldDesc:             DomainOrderValue{value: "-sld"},
	RegistryAccount:     DomainOrderValue{value: "registryAccount"},
	RegistryAccountDesc: DomainOrderValue{value: "-registryAccount"},
	Registry:            DomainOrderValue{value: "registry"},
	RegistryDesc:        DomainOrderValue{value: "-registry"},
	Zone:                DomainOrderValue{value: "zone"},
	ZoneDesc:            DomainOrderValue{value: "-zone"},
	Template:            DomainOrderValue{value: "template"},
	TemplateDesc:        DomainOrderValue{value: "-template"},
	FromText:            rtrOrderText[rtrDomainCondition],
}
