// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrContactFields marks the values of ContactFields, so that they fit no other selection.
type rtrContactFields struct{}

// ContactFieldValue is one name a selection of Contact can make, what ContactFields holds.
type ContactFieldValue = Field[rtrContactFields]

// ContactFields is what a Fields selection of Contact can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a ContactFields.
var ContactFields = struct {
	Customer         ContactFieldValue
	Brand            ContactFieldValue
	Handle           ContactFieldValue
	Organization     ContactFieldValue
	Name             ContactFieldValue
	AddressLine      ContactFieldValue
	PostalCode       ContactFieldValue
	City             ContactFieldValue
	State            ContactFieldValue
	Country          ContactFieldValue
	Email            ContactFieldValue
	Voice            ContactFieldValue
	Fax              ContactFieldValue
	CreatedDate      ContactFieldValue
	UpdatedDate      ContactFieldValue
	Validations      ContactFieldValue
	Verifications    ContactFieldValue
	DisclosedFields  ContactFieldValue
	Registries       ContactFieldValue
	RegistryAccounts ContactFieldValue
	Properties       ContactFieldValue
	// FromText is a name only known as text.
	FromText func(text string) ContactFieldValue
}{
	Customer:         ContactFieldValue{value: "customer"},
	Brand:            ContactFieldValue{value: "brand"},
	Handle:           ContactFieldValue{value: "handle"},
	Organization:     ContactFieldValue{value: "organization"},
	Name:             ContactFieldValue{value: "name"},
	AddressLine:      ContactFieldValue{value: "addressLine"},
	PostalCode:       ContactFieldValue{value: "postalCode"},
	City:             ContactFieldValue{value: "city"},
	State:            ContactFieldValue{value: "state"},
	Country:          ContactFieldValue{value: "country"},
	Email:            ContactFieldValue{value: "email"},
	Voice:            ContactFieldValue{value: "voice"},
	Fax:              ContactFieldValue{value: "fax"},
	CreatedDate:      ContactFieldValue{value: "createdDate"},
	UpdatedDate:      ContactFieldValue{value: "updatedDate"},
	Validations:      ContactFieldValue{value: "validations"},
	Verifications:    ContactFieldValue{value: "verifications"},
	DisclosedFields:  ContactFieldValue{value: "disclosedFields"},
	Registries:       ContactFieldValue{value: "registries"},
	RegistryAccounts: ContactFieldValue{value: "registryAccounts"},
	Properties:       ContactFieldValue{value: "properties"},
	FromText:         rtrFieldText[rtrContactFields],
}
