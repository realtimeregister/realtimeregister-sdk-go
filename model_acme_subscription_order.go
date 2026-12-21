// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ACMESubscriptionOrderValue is one value listAcmeSubscriptions sorts on, what ACMESubscriptionOrder holds.
type ACMESubscriptionOrderValue = Order[rtrAcmeSubscriptionCondition]

// ACMESubscriptionOrder is how listAcmeSubscriptions can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ACMESubscriptionOrder.
var ACMESubscriptionOrder = struct {
	// ID: By id, ascending.
	ID ACMESubscriptionOrderValue
	// IDDesc: By id, descending.
	IDDesc ACMESubscriptionOrderValue
	// Product: By product, ascending.
	Product ACMESubscriptionOrderValue
	// ProductDesc: By product, descending.
	ProductDesc ACMESubscriptionOrderValue
	// Organization: By organization, ascending.
	Organization ACMESubscriptionOrderValue
	// OrganizationDesc: By organization, descending.
	OrganizationDesc ACMESubscriptionOrderValue
	// PostalCode: By postalCode, ascending.
	PostalCode ACMESubscriptionOrderValue
	// PostalCodeDesc: By postalCode, descending.
	PostalCodeDesc ACMESubscriptionOrderValue
	// City: By city, ascending.
	City ACMESubscriptionOrderValue
	// CityDesc: By city, descending.
	CityDesc ACMESubscriptionOrderValue
	// State: By state, ascending.
	State ACMESubscriptionOrderValue
	// StateDesc: By state, descending.
	StateDesc ACMESubscriptionOrderValue
	// Address: By address, ascending.
	Address ACMESubscriptionOrderValue
	// AddressDesc: By address, descending.
	AddressDesc ACMESubscriptionOrderValue
	// Status: By status, ascending.
	Status ACMESubscriptionOrderValue
	// StatusDesc: By status, descending.
	StatusDesc ACMESubscriptionOrderValue
	// Country: By country, ascending.
	Country ACMESubscriptionOrderValue
	// CountryDesc: By country, descending.
	CountryDesc ACMESubscriptionOrderValue
	// ExpiryDate: By expiryDate, ascending.
	ExpiryDate ACMESubscriptionOrderValue
	// ExpiryDateDesc: By expiryDate, descending.
	ExpiryDateDesc ACMESubscriptionOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate ACMESubscriptionOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc ACMESubscriptionOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate ACMESubscriptionOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc ACMESubscriptionOrderValue
	// Period: By period, ascending.
	Period ACMESubscriptionOrderValue
	// PeriodDesc: By period, descending.
	PeriodDesc ACMESubscriptionOrderValue
	// DirectoryURL: By directoryUrl, ascending.
	DirectoryURL ACMESubscriptionOrderValue
	// DirectoryURLDesc: By directoryUrl, descending.
	DirectoryURLDesc ACMESubscriptionOrderValue
	// AutoRenew: By autoRenew, ascending.
	AutoRenew ACMESubscriptionOrderValue
	// AutoRenewDesc: By autoRenew, descending.
	AutoRenewDesc ACMESubscriptionOrderValue
	// OrgValidUntil: By orgValidUntil, ascending.
	OrgValidUntil ACMESubscriptionOrderValue
	// OrgValidUntilDesc: By orgValidUntil, descending.
	OrgValidUntilDesc ACMESubscriptionOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ACMESubscriptionOrderValue
}{
	ID:                ACMESubscriptionOrderValue{value: "id"},
	IDDesc:            ACMESubscriptionOrderValue{value: "-id"},
	Product:           ACMESubscriptionOrderValue{value: "product"},
	ProductDesc:       ACMESubscriptionOrderValue{value: "-product"},
	Organization:      ACMESubscriptionOrderValue{value: "organization"},
	OrganizationDesc:  ACMESubscriptionOrderValue{value: "-organization"},
	PostalCode:        ACMESubscriptionOrderValue{value: "postalCode"},
	PostalCodeDesc:    ACMESubscriptionOrderValue{value: "-postalCode"},
	City:              ACMESubscriptionOrderValue{value: "city"},
	CityDesc:          ACMESubscriptionOrderValue{value: "-city"},
	State:             ACMESubscriptionOrderValue{value: "state"},
	StateDesc:         ACMESubscriptionOrderValue{value: "-state"},
	Address:           ACMESubscriptionOrderValue{value: "address"},
	AddressDesc:       ACMESubscriptionOrderValue{value: "-address"},
	Status:            ACMESubscriptionOrderValue{value: "status"},
	StatusDesc:        ACMESubscriptionOrderValue{value: "-status"},
	Country:           ACMESubscriptionOrderValue{value: "country"},
	CountryDesc:       ACMESubscriptionOrderValue{value: "-country"},
	ExpiryDate:        ACMESubscriptionOrderValue{value: "expiryDate"},
	ExpiryDateDesc:    ACMESubscriptionOrderValue{value: "-expiryDate"},
	CreatedDate:       ACMESubscriptionOrderValue{value: "createdDate"},
	CreatedDateDesc:   ACMESubscriptionOrderValue{value: "-createdDate"},
	UpdatedDate:       ACMESubscriptionOrderValue{value: "updatedDate"},
	UpdatedDateDesc:   ACMESubscriptionOrderValue{value: "-updatedDate"},
	Period:            ACMESubscriptionOrderValue{value: "period"},
	PeriodDesc:        ACMESubscriptionOrderValue{value: "-period"},
	DirectoryURL:      ACMESubscriptionOrderValue{value: "directoryUrl"},
	DirectoryURLDesc:  ACMESubscriptionOrderValue{value: "-directoryUrl"},
	AutoRenew:         ACMESubscriptionOrderValue{value: "autoRenew"},
	AutoRenewDesc:     ACMESubscriptionOrderValue{value: "-autoRenew"},
	OrgValidUntil:     ACMESubscriptionOrderValue{value: "orgValidUntil"},
	OrgValidUntilDesc: ACMESubscriptionOrderValue{value: "-orgValidUntil"},
	FromText:          rtrOrderText[rtrAcmeSubscriptionCondition],
}
