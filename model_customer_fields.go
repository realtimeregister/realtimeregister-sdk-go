// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrCustomerFields marks the values of CustomerFields, so that they fit no other selection.
type rtrCustomerFields struct{}

// CustomerFieldValue is one name a selection of Customer can make, what CustomerFields holds.
type CustomerFieldValue = Field[rtrCustomerFields]

// CustomerFields is what a Fields selection of Customer can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a CustomerFields.
var CustomerFields = struct {
	Handle                          CustomerFieldValue
	Organization                    CustomerFieldValue
	Name                            CustomerFieldValue
	Gender                          CustomerFieldValue
	AddressLine                     CustomerFieldValue
	PostalCode                      CustomerFieldValue
	City                            CustomerFieldValue
	State                           CustomerFieldValue
	Country                         CustomerFieldValue
	Email                           CustomerFieldValue
	Voice                           CustomerFieldValue
	Fax                             CustomerFieldValue
	VATNumber                       CustomerFieldValue
	Coc                             CustomerFieldValue
	Active                          CustomerFieldValue
	CreatedDate                     CustomerFieldValue
	UpdatedDate                     CustomerFieldValue
	Roles                           CustomerFieldValue
	Features                        CustomerFieldValue
	DefaultPrivacyProtectSetting    CustomerFieldValue
	AbuseContact                    CustomerFieldValue
	DataProtectionOfficer           CustomerFieldValue
	GDPRRepresentative              CustomerFieldValue
	AllowInternalTransfer           CustomerFieldValue
	AutoAddClientTransferProhibited CustomerFieldValue
	PleskAccount                    CustomerFieldValue
	WebhookSettings                 CustomerFieldValue
	Permissions                     CustomerFieldValue
	// FromText is a name only known as text.
	FromText func(text string) CustomerFieldValue
}{
	Handle:                          CustomerFieldValue{value: "handle"},
	Organization:                    CustomerFieldValue{value: "organization"},
	Name:                            CustomerFieldValue{value: "name"},
	Gender:                          CustomerFieldValue{value: "gender"},
	AddressLine:                     CustomerFieldValue{value: "addressLine"},
	PostalCode:                      CustomerFieldValue{value: "postalCode"},
	City:                            CustomerFieldValue{value: "city"},
	State:                           CustomerFieldValue{value: "state"},
	Country:                         CustomerFieldValue{value: "country"},
	Email:                           CustomerFieldValue{value: "email"},
	Voice:                           CustomerFieldValue{value: "voice"},
	Fax:                             CustomerFieldValue{value: "fax"},
	VATNumber:                       CustomerFieldValue{value: "vatNumber"},
	Coc:                             CustomerFieldValue{value: "coc"},
	Active:                          CustomerFieldValue{value: "active"},
	CreatedDate:                     CustomerFieldValue{value: "createdDate"},
	UpdatedDate:                     CustomerFieldValue{value: "updatedDate"},
	Roles:                           CustomerFieldValue{value: "roles"},
	Features:                        CustomerFieldValue{value: "features"},
	DefaultPrivacyProtectSetting:    CustomerFieldValue{value: "defaultPrivacyProtectSetting"},
	AbuseContact:                    CustomerFieldValue{value: "abuseContact"},
	DataProtectionOfficer:           CustomerFieldValue{value: "dataProtectionOfficer"},
	GDPRRepresentative:              CustomerFieldValue{value: "gdprRepresentative"},
	AllowInternalTransfer:           CustomerFieldValue{value: "allowInternalTransfer"},
	AutoAddClientTransferProhibited: CustomerFieldValue{value: "autoAddClientTransferProhibited"},
	PleskAccount:                    CustomerFieldValue{value: "pleskAccount"},
	WebhookSettings:                 CustomerFieldValue{value: "webhookSettings"},
	Permissions:                     CustomerFieldValue{value: "permissions"},
	FromText:                        rtrFieldText[rtrCustomerFields],
}
