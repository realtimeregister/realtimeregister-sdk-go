// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrAcmeSubscriptionFields marks the values of ACMESubscriptionFields, so that they fit no other selection.
type rtrAcmeSubscriptionFields struct{}

// ACMESubscriptionFieldValue is one name a selection of ACMESubscription can make, what ACMESubscriptionFields holds.
type ACMESubscriptionFieldValue = Field[rtrAcmeSubscriptionFields]

// ACMESubscriptionFields is what a Fields selection of ACMESubscription can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a ACMESubscriptionFields.
var ACMESubscriptionFields = struct {
	ID            ACMESubscriptionFieldValue
	Provider      ACMESubscriptionFieldValue
	Customer      ACMESubscriptionFieldValue
	Product       ACMESubscriptionFieldValue
	Organization  ACMESubscriptionFieldValue
	Address       ACMESubscriptionFieldValue
	City          ACMESubscriptionFieldValue
	State         ACMESubscriptionFieldValue
	PostalCode    ACMESubscriptionFieldValue
	Country       ACMESubscriptionFieldValue
	Approver      ACMESubscriptionFieldValue
	ExpiryDate    ACMESubscriptionFieldValue
	CreatedDate   ACMESubscriptionFieldValue
	UpdatedDate   ACMESubscriptionFieldValue
	Period        ACMESubscriptionFieldValue
	DirectoryURL  ACMESubscriptionFieldValue
	AutoRenew     ACMESubscriptionFieldValue
	OrgValidUntil ACMESubscriptionFieldValue
	Status        ACMESubscriptionFieldValue
	DomainNames   ACMESubscriptionFieldValue
	// FromText is a name only known as text.
	FromText func(text string) ACMESubscriptionFieldValue
}{
	ID:            ACMESubscriptionFieldValue{value: "id"},
	Provider:      ACMESubscriptionFieldValue{value: "provider"},
	Customer:      ACMESubscriptionFieldValue{value: "customer"},
	Product:       ACMESubscriptionFieldValue{value: "product"},
	Organization:  ACMESubscriptionFieldValue{value: "organization"},
	Address:       ACMESubscriptionFieldValue{value: "address"},
	City:          ACMESubscriptionFieldValue{value: "city"},
	State:         ACMESubscriptionFieldValue{value: "state"},
	PostalCode:    ACMESubscriptionFieldValue{value: "postalCode"},
	Country:       ACMESubscriptionFieldValue{value: "country"},
	Approver:      ACMESubscriptionFieldValue{value: "approver"},
	ExpiryDate:    ACMESubscriptionFieldValue{value: "expiryDate"},
	CreatedDate:   ACMESubscriptionFieldValue{value: "createdDate"},
	UpdatedDate:   ACMESubscriptionFieldValue{value: "updatedDate"},
	Period:        ACMESubscriptionFieldValue{value: "period"},
	DirectoryURL:  ACMESubscriptionFieldValue{value: "directoryUrl"},
	AutoRenew:     ACMESubscriptionFieldValue{value: "autoRenew"},
	OrgValidUntil: ACMESubscriptionFieldValue{value: "orgValidUntil"},
	Status:        ACMESubscriptionFieldValue{value: "status"},
	DomainNames:   ACMESubscriptionFieldValue{value: "domainNames"},
	FromText:      rtrFieldText[rtrAcmeSubscriptionFields],
}
