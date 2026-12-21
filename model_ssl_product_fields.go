// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrSslProductFields marks the values of SSLProductFields, so that they fit no other selection.
type rtrSslProductFields struct{}

// SSLProductFieldValue is one name a selection of SSLProduct can make, what SSLProductFields holds.
type SSLProductFieldValue = Field[rtrSslProductFields]

// SSLProductFields is what a Fields selection of SSLProduct can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a SSLProductFields.
var SSLProductFields = struct {
	Product         SSLProductFieldValue
	Brand           SSLProductFieldValue
	Name            SSLProductFieldValue
	ValidationType  SSLProductFieldValue
	CertificateType SSLProductFieldValue
	Warranty        SSLProductFieldValue
	IssueTime       SSLProductFieldValue
	IncludedDomains SSLProductFieldValue
	MaxDomains      SSLProductFieldValue
	RenewalWindow   SSLProductFieldValue
	Features        SSLProductFieldValue
	RequiredFields  SSLProductFieldValue
	OptionalFields  SSLProductFieldValue
	Periods         SSLProductFieldValue
	RenewFrom       SSLProductFieldValue
	// FromText is a name only known as text.
	FromText func(text string) SSLProductFieldValue
}{
	Product:         SSLProductFieldValue{value: "product"},
	Brand:           SSLProductFieldValue{value: "brand"},
	Name:            SSLProductFieldValue{value: "name"},
	ValidationType:  SSLProductFieldValue{value: "validationType"},
	CertificateType: SSLProductFieldValue{value: "certificateType"},
	Warranty:        SSLProductFieldValue{value: "warranty"},
	IssueTime:       SSLProductFieldValue{value: "issueTime"},
	IncludedDomains: SSLProductFieldValue{value: "includedDomains"},
	MaxDomains:      SSLProductFieldValue{value: "maxDomains"},
	RenewalWindow:   SSLProductFieldValue{value: "renewalWindow"},
	Features:        SSLProductFieldValue{value: "features"},
	RequiredFields:  SSLProductFieldValue{value: "requiredFields"},
	OptionalFields:  SSLProductFieldValue{value: "optionalFields"},
	Periods:         SSLProductFieldValue{value: "periods"},
	RenewFrom:       SSLProductFieldValue{value: "renewFrom"},
	FromText:        rtrFieldText[rtrSslProductFields],
}
