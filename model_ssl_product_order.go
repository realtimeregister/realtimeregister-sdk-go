// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SSLProductOrderValue is one value listSslProducts sorts on, what SSLProductOrder holds.
type SSLProductOrderValue = Order[rtrSslProductCondition]

// SSLProductOrder is how listSslProducts can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a SSLProductOrder.
var SSLProductOrder = struct {
	// Product: By product, ascending.
	Product SSLProductOrderValue
	// ProductDesc: By product, descending.
	ProductDesc SSLProductOrderValue
	// Brand: By brand, ascending.
	Brand SSLProductOrderValue
	// BrandDesc: By brand, descending.
	BrandDesc SSLProductOrderValue
	// Name: By name, ascending.
	Name SSLProductOrderValue
	// NameDesc: By name, descending.
	NameDesc SSLProductOrderValue
	// ValidationType: By validationType, ascending.
	ValidationType SSLProductOrderValue
	// ValidationTypeDesc: By validationType, descending.
	ValidationTypeDesc SSLProductOrderValue
	// CertificateType: By certificateType, ascending.
	CertificateType SSLProductOrderValue
	// CertificateTypeDesc: By certificateType, descending.
	CertificateTypeDesc SSLProductOrderValue
	// Warranty: By warranty, ascending.
	Warranty SSLProductOrderValue
	// WarrantyDesc: By warranty, descending.
	WarrantyDesc SSLProductOrderValue
	// IssueTime: By issueTime, ascending.
	IssueTime SSLProductOrderValue
	// IssueTimeDesc: By issueTime, descending.
	IssueTimeDesc SSLProductOrderValue
	// IncludedDomains: By includedDomains, ascending.
	IncludedDomains SSLProductOrderValue
	// IncludedDomainsDesc: By includedDomains, descending.
	IncludedDomainsDesc SSLProductOrderValue
	// MaxDomains: By maxDomains, ascending.
	MaxDomains SSLProductOrderValue
	// MaxDomainsDesc: By maxDomains, descending.
	MaxDomainsDesc SSLProductOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) SSLProductOrderValue
}{
	Product:             SSLProductOrderValue{value: "product"},
	ProductDesc:         SSLProductOrderValue{value: "-product"},
	Brand:               SSLProductOrderValue{value: "brand"},
	BrandDesc:           SSLProductOrderValue{value: "-brand"},
	Name:                SSLProductOrderValue{value: "name"},
	NameDesc:            SSLProductOrderValue{value: "-name"},
	ValidationType:      SSLProductOrderValue{value: "validationType"},
	ValidationTypeDesc:  SSLProductOrderValue{value: "-validationType"},
	CertificateType:     SSLProductOrderValue{value: "certificateType"},
	CertificateTypeDesc: SSLProductOrderValue{value: "-certificateType"},
	Warranty:            SSLProductOrderValue{value: "warranty"},
	WarrantyDesc:        SSLProductOrderValue{value: "-warranty"},
	IssueTime:           SSLProductOrderValue{value: "issueTime"},
	IssueTimeDesc:       SSLProductOrderValue{value: "-issueTime"},
	IncludedDomains:     SSLProductOrderValue{value: "includedDomains"},
	IncludedDomainsDesc: SSLProductOrderValue{value: "-includedDomains"},
	MaxDomains:          SSLProductOrderValue{value: "maxDomains"},
	MaxDomainsDesc:      SSLProductOrderValue{value: "-maxDomains"},
	FromText:            rtrOrderText[rtrSslProductCondition],
}
