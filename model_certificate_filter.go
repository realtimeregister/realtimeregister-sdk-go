// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// CertificateCondition is a condition of listCertificates, what CertificateFilter builds.
type CertificateCondition = Filter[rtrCertificateCondition]

// rtrCertificateCondition marks what belongs to listCertificates.
type rtrCertificateCondition struct{}

// CertificateFilter is the typed filter of listCertificates: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a CertificateFilter. Field is the text handle
// for a name only known as text.
var CertificateFilter = struct {
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrCertificateCondition]
	// DomainName is `domainName`, a string. The listing can also order by it.
	DomainName TextField[rtrCertificateCondition]
	// ValidationType is `validationType`, an enum value. The listing can also order by it.
	ValidationType EnumField[SSLValidationType, rtrCertificateCondition]
	// CertificateType is `certificateType`, an enum value. The listing can also order by it.
	CertificateType EnumField[CertificateType, rtrCertificateCondition]
	// Product is `product`, a string. The listing can also order by it.
	Product TextField[rtrCertificateCondition]
	// Organization is `organization`, a string. The listing can also order by it.
	Organization TextField[rtrCertificateCondition]
	// Department is `department`, a string. The listing can also order by it.
	Department TextField[rtrCertificateCondition]
	// ProviderID is `providerId`, a string. The listing can also order by it.
	ProviderID TextField[rtrCertificateCondition]
	// PostalCode is `postalCode`, a string. The listing can also order by it.
	PostalCode TextField[rtrCertificateCondition]
	// City is `city`, a string. The listing can also order by it.
	City TextField[rtrCertificateCondition]
	// State is `state`, a string. The listing can also order by it.
	State TextField[rtrCertificateCondition]
	// Country is `country`, a string. The listing can also order by it.
	Country TextField[rtrCertificateCondition]
	// StartDate is `startDate`, a timestamp. The listing can also order by it.
	StartDate TimeField[rtrCertificateCondition]
	// ExpiryDate is `expiryDate`, a timestamp. The listing can also order by it.
	ExpiryDate TimeField[rtrCertificateCondition]
	// SubscriptionEndDate is `subscriptionEndDate`, a timestamp. The listing can also order by it.
	SubscriptionEndDate TimeField[rtrCertificateCondition]
	// Contact is `contact`, a string. The listing can also order by it.
	Contact TextField[rtrCertificateCondition]
	// Coc is `coc`, a string. The listing can also order by it.
	Coc TextField[rtrCertificateCondition]
	// Status is `status`, an enum value. The listing can also order by it.
	Status EnumField[CertificateStatus, rtrCertificateCondition]
	// PublicKeyAlgorithm is `publicKeyAlgorithm`, an enum value. The listing can also order by it.
	PublicKeyAlgorithm EnumField[PublicKeyAlgorithm, rtrCertificateCondition]
	// PublicKeySize is `publicKeySize`, an integer. The listing can also order by it.
	PublicKeySize NumberField[int32, rtrCertificateCondition]
	// Fingerprint is `fingerprint`, a string. The listing can also order by it.
	Fingerprint TextField[rtrCertificateCondition]
	// Process is `process`, an integer. The listing can also order by it.
	Process NumberField[int64, rtrCertificateCondition]
	// AddressLine is `addressLine`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	AddressLine TextField[rtrCertificateCondition]
	// SAN is `san`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	SAN TextField[rtrCertificateCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrCertificateCondition]
}{
	ID:                  NumberField[int64, rtrCertificateCondition]{field: "id"},
	DomainName:          TextField[rtrCertificateCondition]{field: "domainName"},
	ValidationType:      EnumField[SSLValidationType, rtrCertificateCondition]{field: "validationType"},
	CertificateType:     EnumField[CertificateType, rtrCertificateCondition]{field: "certificateType"},
	Product:             TextField[rtrCertificateCondition]{field: "product"},
	Organization:        TextField[rtrCertificateCondition]{field: "organization"},
	Department:          TextField[rtrCertificateCondition]{field: "department"},
	ProviderID:          TextField[rtrCertificateCondition]{field: "providerId"},
	PostalCode:          TextField[rtrCertificateCondition]{field: "postalCode"},
	City:                TextField[rtrCertificateCondition]{field: "city"},
	State:               TextField[rtrCertificateCondition]{field: "state"},
	Country:             TextField[rtrCertificateCondition]{field: "country"},
	StartDate:           TimeField[rtrCertificateCondition]{field: "startDate"},
	ExpiryDate:          TimeField[rtrCertificateCondition]{field: "expiryDate"},
	SubscriptionEndDate: TimeField[rtrCertificateCondition]{field: "subscriptionEndDate"},
	Contact:             TextField[rtrCertificateCondition]{field: "contact"},
	Coc:                 TextField[rtrCertificateCondition]{field: "coc"},
	Status:              EnumField[CertificateStatus, rtrCertificateCondition]{field: "status"},
	PublicKeyAlgorithm:  EnumField[PublicKeyAlgorithm, rtrCertificateCondition]{field: "publicKeyAlgorithm"},
	PublicKeySize:       NumberField[int32, rtrCertificateCondition]{field: "publicKeySize"},
	Fingerprint:         TextField[rtrCertificateCondition]{field: "fingerprint"},
	Process:             NumberField[int64, rtrCertificateCondition]{field: "process"},
	AddressLine:         TextField[rtrCertificateCondition]{field: "addressLine"},
	SAN:                 TextField[rtrCertificateCondition]{field: "san"},
	Field:               rtrFilterField[rtrCertificateCondition],
}
