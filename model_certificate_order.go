// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// CertificateOrderValue is one value listCertificates sorts on, what CertificateOrder holds.
type CertificateOrderValue = Order[rtrCertificateCondition]

// CertificateOrder is how listCertificates can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a CertificateOrder.
var CertificateOrder = struct {
	// ID: By id, ascending.
	ID CertificateOrderValue
	// IDDesc: By id, descending.
	IDDesc CertificateOrderValue
	// DomainName: By domainName, ascending.
	DomainName CertificateOrderValue
	// DomainNameDesc: By domainName, descending.
	DomainNameDesc CertificateOrderValue
	// ValidationType: By validationType, ascending.
	ValidationType CertificateOrderValue
	// ValidationTypeDesc: By validationType, descending.
	ValidationTypeDesc CertificateOrderValue
	// CertificateType: By certificateType, ascending.
	CertificateType CertificateOrderValue
	// CertificateTypeDesc: By certificateType, descending.
	CertificateTypeDesc CertificateOrderValue
	// Product: By product, ascending.
	Product CertificateOrderValue
	// ProductDesc: By product, descending.
	ProductDesc CertificateOrderValue
	// Organization: By organization, ascending.
	Organization CertificateOrderValue
	// OrganizationDesc: By organization, descending.
	OrganizationDesc CertificateOrderValue
	// Department: By department, ascending.
	Department CertificateOrderValue
	// DepartmentDesc: By department, descending.
	DepartmentDesc CertificateOrderValue
	// ProviderID: By providerId, ascending.
	ProviderID CertificateOrderValue
	// ProviderIDDesc: By providerId, descending.
	ProviderIDDesc CertificateOrderValue
	// PostalCode: By postalCode, ascending.
	PostalCode CertificateOrderValue
	// PostalCodeDesc: By postalCode, descending.
	PostalCodeDesc CertificateOrderValue
	// City: By city, ascending.
	City CertificateOrderValue
	// CityDesc: By city, descending.
	CityDesc CertificateOrderValue
	// State: By state, ascending.
	State CertificateOrderValue
	// StateDesc: By state, descending.
	StateDesc CertificateOrderValue
	// Country: By country, ascending.
	Country CertificateOrderValue
	// CountryDesc: By country, descending.
	CountryDesc CertificateOrderValue
	// StartDate: By startDate, ascending.
	StartDate CertificateOrderValue
	// StartDateDesc: By startDate, descending.
	StartDateDesc CertificateOrderValue
	// ExpiryDate: By expiryDate, ascending.
	ExpiryDate CertificateOrderValue
	// ExpiryDateDesc: By expiryDate, descending.
	ExpiryDateDesc CertificateOrderValue
	// SubscriptionEndDate: By subscriptionEndDate, ascending.
	SubscriptionEndDate CertificateOrderValue
	// SubscriptionEndDateDesc: By subscriptionEndDate, descending.
	SubscriptionEndDateDesc CertificateOrderValue
	// Contact: By contact, ascending.
	Contact CertificateOrderValue
	// ContactDesc: By contact, descending.
	ContactDesc CertificateOrderValue
	// Coc: By coc, ascending.
	Coc CertificateOrderValue
	// CocDesc: By coc, descending.
	CocDesc CertificateOrderValue
	// Status: By status, ascending.
	Status CertificateOrderValue
	// StatusDesc: By status, descending.
	StatusDesc CertificateOrderValue
	// PublicKeyAlgorithm: By publicKeyAlgorithm, ascending.
	PublicKeyAlgorithm CertificateOrderValue
	// PublicKeyAlgorithmDesc: By publicKeyAlgorithm, descending.
	PublicKeyAlgorithmDesc CertificateOrderValue
	// PublicKeySize: By publicKeySize, ascending.
	PublicKeySize CertificateOrderValue
	// PublicKeySizeDesc: By publicKeySize, descending.
	PublicKeySizeDesc CertificateOrderValue
	// Fingerprint: By fingerprint, ascending.
	Fingerprint CertificateOrderValue
	// FingerprintDesc: By fingerprint, descending.
	FingerprintDesc CertificateOrderValue
	// Process: By process, ascending.
	Process CertificateOrderValue
	// ProcessDesc: By process, descending.
	ProcessDesc CertificateOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) CertificateOrderValue
}{
	ID:                      CertificateOrderValue{value: "id"},
	IDDesc:                  CertificateOrderValue{value: "-id"},
	DomainName:              CertificateOrderValue{value: "domainName"},
	DomainNameDesc:          CertificateOrderValue{value: "-domainName"},
	ValidationType:          CertificateOrderValue{value: "validationType"},
	ValidationTypeDesc:      CertificateOrderValue{value: "-validationType"},
	CertificateType:         CertificateOrderValue{value: "certificateType"},
	CertificateTypeDesc:     CertificateOrderValue{value: "-certificateType"},
	Product:                 CertificateOrderValue{value: "product"},
	ProductDesc:             CertificateOrderValue{value: "-product"},
	Organization:            CertificateOrderValue{value: "organization"},
	OrganizationDesc:        CertificateOrderValue{value: "-organization"},
	Department:              CertificateOrderValue{value: "department"},
	DepartmentDesc:          CertificateOrderValue{value: "-department"},
	ProviderID:              CertificateOrderValue{value: "providerId"},
	ProviderIDDesc:          CertificateOrderValue{value: "-providerId"},
	PostalCode:              CertificateOrderValue{value: "postalCode"},
	PostalCodeDesc:          CertificateOrderValue{value: "-postalCode"},
	City:                    CertificateOrderValue{value: "city"},
	CityDesc:                CertificateOrderValue{value: "-city"},
	State:                   CertificateOrderValue{value: "state"},
	StateDesc:               CertificateOrderValue{value: "-state"},
	Country:                 CertificateOrderValue{value: "country"},
	CountryDesc:             CertificateOrderValue{value: "-country"},
	StartDate:               CertificateOrderValue{value: "startDate"},
	StartDateDesc:           CertificateOrderValue{value: "-startDate"},
	ExpiryDate:              CertificateOrderValue{value: "expiryDate"},
	ExpiryDateDesc:          CertificateOrderValue{value: "-expiryDate"},
	SubscriptionEndDate:     CertificateOrderValue{value: "subscriptionEndDate"},
	SubscriptionEndDateDesc: CertificateOrderValue{value: "-subscriptionEndDate"},
	Contact:                 CertificateOrderValue{value: "contact"},
	ContactDesc:             CertificateOrderValue{value: "-contact"},
	Coc:                     CertificateOrderValue{value: "coc"},
	CocDesc:                 CertificateOrderValue{value: "-coc"},
	Status:                  CertificateOrderValue{value: "status"},
	StatusDesc:              CertificateOrderValue{value: "-status"},
	PublicKeyAlgorithm:      CertificateOrderValue{value: "publicKeyAlgorithm"},
	PublicKeyAlgorithmDesc:  CertificateOrderValue{value: "-publicKeyAlgorithm"},
	PublicKeySize:           CertificateOrderValue{value: "publicKeySize"},
	PublicKeySizeDesc:       CertificateOrderValue{value: "-publicKeySize"},
	Fingerprint:             CertificateOrderValue{value: "fingerprint"},
	FingerprintDesc:         CertificateOrderValue{value: "-fingerprint"},
	Process:                 CertificateOrderValue{value: "process"},
	ProcessDesc:             CertificateOrderValue{value: "-process"},
	FromText:                rtrOrderText[rtrCertificateCondition],
}
