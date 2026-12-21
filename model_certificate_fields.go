// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrCertificateFields marks the values of CertificateFields, so that they fit no other selection.
type rtrCertificateFields struct{}

// CertificateFieldValue is one name a selection of Certificate can make, what CertificateFields holds.
type CertificateFieldValue = Field[rtrCertificateFields]

// CertificateFields is what a Fields selection of Certificate can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a CertificateFields.
var CertificateFields = struct {
	ID                  CertificateFieldValue
	Provider            CertificateFieldValue
	Contact             CertificateFieldValue
	Customer            CertificateFieldValue
	ValidationType      CertificateFieldValue
	CertificateType     CertificateFieldValue
	Product             CertificateFieldValue
	CSR                 CertificateFieldValue
	DomainName          CertificateFieldValue
	Organization        CertificateFieldValue
	Department          CertificateFieldValue
	AddressLine         CertificateFieldValue
	City                CertificateFieldValue
	State               CertificateFieldValue
	PostalCode          CertificateFieldValue
	Country             CertificateFieldValue
	Coc                 CertificateFieldValue
	Properties          CertificateFieldValue
	ProviderID          CertificateFieldValue
	Process             CertificateFieldValue
	ExpiryDate          CertificateFieldValue
	StartDate           CertificateFieldValue
	SubscriptionEndDate CertificateFieldValue
	SAN                 CertificateFieldValue
	Status              CertificateFieldValue
	PublicKeyAlgorithm  CertificateFieldValue
	PublicKeySize       CertificateFieldValue
	Certificate         CertificateFieldValue
	Fingerprint         CertificateFieldValue
	// FromText is a name only known as text.
	FromText func(text string) CertificateFieldValue
}{
	ID:                  CertificateFieldValue{value: "id"},
	Provider:            CertificateFieldValue{value: "provider"},
	Contact:             CertificateFieldValue{value: "contact"},
	Customer:            CertificateFieldValue{value: "customer"},
	ValidationType:      CertificateFieldValue{value: "validationType"},
	CertificateType:     CertificateFieldValue{value: "certificateType"},
	Product:             CertificateFieldValue{value: "product"},
	CSR:                 CertificateFieldValue{value: "csr"},
	DomainName:          CertificateFieldValue{value: "domainName"},
	Organization:        CertificateFieldValue{value: "organization"},
	Department:          CertificateFieldValue{value: "department"},
	AddressLine:         CertificateFieldValue{value: "addressLine"},
	City:                CertificateFieldValue{value: "city"},
	State:               CertificateFieldValue{value: "state"},
	PostalCode:          CertificateFieldValue{value: "postalCode"},
	Country:             CertificateFieldValue{value: "country"},
	Coc:                 CertificateFieldValue{value: "coc"},
	Properties:          CertificateFieldValue{value: "properties"},
	ProviderID:          CertificateFieldValue{value: "providerId"},
	Process:             CertificateFieldValue{value: "process"},
	ExpiryDate:          CertificateFieldValue{value: "expiryDate"},
	StartDate:           CertificateFieldValue{value: "startDate"},
	SubscriptionEndDate: CertificateFieldValue{value: "subscriptionEndDate"},
	SAN:                 CertificateFieldValue{value: "san"},
	Status:              CertificateFieldValue{value: "status"},
	PublicKeyAlgorithm:  CertificateFieldValue{value: "publicKeyAlgorithm"},
	PublicKeySize:       CertificateFieldValue{value: "publicKeySize"},
	Certificate:         CertificateFieldValue{value: "certificate"},
	Fingerprint:         CertificateFieldValue{value: "fingerprint"},
	FromText:            rtrFieldText[rtrCertificateFields],
}
