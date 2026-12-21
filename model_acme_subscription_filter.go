// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ACMESubscriptionCondition is a condition of listAcmeSubscriptions, what ACMESubscriptionFilter builds.
type ACMESubscriptionCondition = Filter[rtrAcmeSubscriptionCondition]

// rtrAcmeSubscriptionCondition marks what belongs to listAcmeSubscriptions.
type rtrAcmeSubscriptionCondition struct{}

// ACMESubscriptionFilter is the typed filter of listAcmeSubscriptions: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ACMESubscriptionFilter. Field is the text handle
// for a name only known as text.
var ACMESubscriptionFilter = struct {
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrAcmeSubscriptionCondition]
	// DomainNames is `domainNames`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	DomainNames TextField[rtrAcmeSubscriptionCondition]
	// Product is `product`, a string. The listing can also order by it.
	Product TextField[rtrAcmeSubscriptionCondition]
	// Organization is `organization`, a string. The listing can also order by it.
	Organization TextField[rtrAcmeSubscriptionCondition]
	// PostalCode is `postalCode`, a string. The listing can also order by it.
	PostalCode TextField[rtrAcmeSubscriptionCondition]
	// City is `city`, a string. The listing can also order by it.
	City TextField[rtrAcmeSubscriptionCondition]
	// State is `state`, a string. The listing can also order by it.
	State TextField[rtrAcmeSubscriptionCondition]
	// Address is `address`, a string. The listing can also order by it.
	Address TextField[rtrAcmeSubscriptionCondition]
	// Status is `status`, an enum value. The listing can also order by it.
	Status EnumField[ACMESubscriptionStatus, rtrAcmeSubscriptionCondition]
	// Country is `country`, a string. The listing can also order by it.
	Country TextField[rtrAcmeSubscriptionCondition]
	// ExpiryDate is `expiryDate`, a timestamp. The listing can also order by it.
	ExpiryDate TimeField[rtrAcmeSubscriptionCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrAcmeSubscriptionCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrAcmeSubscriptionCondition]
	// Period is `period`, an integer. The listing can also order by it.
	Period NumberField[int32, rtrAcmeSubscriptionCondition]
	// DirectoryURL is `directoryUrl`, a string. The listing can also order by it.
	DirectoryURL TextField[rtrAcmeSubscriptionCondition]
	// AutoRenew is `autoRenew`, a boolean. The listing can also order by it.
	AutoRenew BooleanField[rtrAcmeSubscriptionCondition]
	// OrgValidUntil is `orgValidUntil`, a timestamp. The listing can also order by it.
	OrgValidUntil TimeField[rtrAcmeSubscriptionCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrAcmeSubscriptionCondition]
}{
	ID:            NumberField[int64, rtrAcmeSubscriptionCondition]{field: "id"},
	DomainNames:   TextField[rtrAcmeSubscriptionCondition]{field: "domainNames"},
	Product:       TextField[rtrAcmeSubscriptionCondition]{field: "product"},
	Organization:  TextField[rtrAcmeSubscriptionCondition]{field: "organization"},
	PostalCode:    TextField[rtrAcmeSubscriptionCondition]{field: "postalCode"},
	City:          TextField[rtrAcmeSubscriptionCondition]{field: "city"},
	State:         TextField[rtrAcmeSubscriptionCondition]{field: "state"},
	Address:       TextField[rtrAcmeSubscriptionCondition]{field: "address"},
	Status:        EnumField[ACMESubscriptionStatus, rtrAcmeSubscriptionCondition]{field: "status"},
	Country:       TextField[rtrAcmeSubscriptionCondition]{field: "country"},
	ExpiryDate:    TimeField[rtrAcmeSubscriptionCondition]{field: "expiryDate"},
	CreatedDate:   TimeField[rtrAcmeSubscriptionCondition]{field: "createdDate"},
	UpdatedDate:   TimeField[rtrAcmeSubscriptionCondition]{field: "updatedDate"},
	Period:        NumberField[int32, rtrAcmeSubscriptionCondition]{field: "period"},
	DirectoryURL:  TextField[rtrAcmeSubscriptionCondition]{field: "directoryUrl"},
	AutoRenew:     BooleanField[rtrAcmeSubscriptionCondition]{field: "autoRenew"},
	OrgValidUntil: TimeField[rtrAcmeSubscriptionCondition]{field: "orgValidUntil"},
	Field:         rtrFilterField[rtrAcmeSubscriptionCondition],
}
