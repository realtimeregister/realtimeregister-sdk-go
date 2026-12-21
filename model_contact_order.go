// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ContactOrderValue is one value listContacts sorts on, what ContactOrder holds.
type ContactOrderValue = Order[rtrContactCondition]

// ContactOrder is how listContacts can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ContactOrder.
var ContactOrder = struct {
	// Handle: By handle, ascending.
	Handle ContactOrderValue
	// HandleDesc: By handle, descending.
	HandleDesc ContactOrderValue
	// Organization: By organization, ascending.
	Organization ContactOrderValue
	// OrganizationDesc: By organization, descending.
	OrganizationDesc ContactOrderValue
	// Name: By name, ascending.
	Name ContactOrderValue
	// NameDesc: By name, descending.
	NameDesc ContactOrderValue
	// PostalCode: By postalCode, ascending.
	PostalCode ContactOrderValue
	// PostalCodeDesc: By postalCode, descending.
	PostalCodeDesc ContactOrderValue
	// City: By city, ascending.
	City ContactOrderValue
	// CityDesc: By city, descending.
	CityDesc ContactOrderValue
	// State: By state, ascending.
	State ContactOrderValue
	// StateDesc: By state, descending.
	StateDesc ContactOrderValue
	// Country: By country, ascending.
	Country ContactOrderValue
	// CountryDesc: By country, descending.
	CountryDesc ContactOrderValue
	// Email: By email, ascending.
	Email ContactOrderValue
	// EmailDesc: By email, descending.
	EmailDesc ContactOrderValue
	// Voice: By voice, ascending.
	Voice ContactOrderValue
	// VoiceDesc: By voice, descending.
	VoiceDesc ContactOrderValue
	// Fax: By fax, ascending.
	Fax ContactOrderValue
	// FaxDesc: By fax, descending.
	FaxDesc ContactOrderValue
	// Brand: By brand, ascending.
	Brand ContactOrderValue
	// BrandDesc: By brand, descending.
	BrandDesc ContactOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate ContactOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc ContactOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate ContactOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc ContactOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ContactOrderValue
}{
	Handle:           ContactOrderValue{value: "handle"},
	HandleDesc:       ContactOrderValue{value: "-handle"},
	Organization:     ContactOrderValue{value: "organization"},
	OrganizationDesc: ContactOrderValue{value: "-organization"},
	Name:             ContactOrderValue{value: "name"},
	NameDesc:         ContactOrderValue{value: "-name"},
	PostalCode:       ContactOrderValue{value: "postalCode"},
	PostalCodeDesc:   ContactOrderValue{value: "-postalCode"},
	City:             ContactOrderValue{value: "city"},
	CityDesc:         ContactOrderValue{value: "-city"},
	State:            ContactOrderValue{value: "state"},
	StateDesc:        ContactOrderValue{value: "-state"},
	Country:          ContactOrderValue{value: "country"},
	CountryDesc:      ContactOrderValue{value: "-country"},
	Email:            ContactOrderValue{value: "email"},
	EmailDesc:        ContactOrderValue{value: "-email"},
	Voice:            ContactOrderValue{value: "voice"},
	VoiceDesc:        ContactOrderValue{value: "-voice"},
	Fax:              ContactOrderValue{value: "fax"},
	FaxDesc:          ContactOrderValue{value: "-fax"},
	Brand:            ContactOrderValue{value: "brand"},
	BrandDesc:        ContactOrderValue{value: "-brand"},
	CreatedDate:      ContactOrderValue{value: "createdDate"},
	CreatedDateDesc:  ContactOrderValue{value: "-createdDate"},
	UpdatedDate:      ContactOrderValue{value: "updatedDate"},
	UpdatedDateDesc:  ContactOrderValue{value: "-updatedDate"},
	FromText:         rtrOrderText[rtrContactCondition],
}
