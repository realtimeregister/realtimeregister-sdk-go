// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SSLProductCondition is a condition of listSslProducts, what SSLProductFilter builds.
type SSLProductCondition = Filter[rtrSslProductCondition]

// rtrSslProductCondition marks what belongs to listSslProducts.
type rtrSslProductCondition struct{}

// SSLProductFilter is the typed filter of listSslProducts: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a SSLProductFilter. Field is the text handle
// for a name only known as text.
var SSLProductFilter = struct {
	// Product is `product`, a string. The listing can also order by it.
	Product TextField[rtrSslProductCondition]
	// Brand is `brand`, a string. The listing can also order by it.
	Brand TextField[rtrSslProductCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrSslProductCondition]
	// ValidationType is `validationType`, an enum value. The listing can also order by it.
	ValidationType EnumField[SSLValidationType, rtrSslProductCondition]
	// CertificateType is `certificateType`, an enum value. The listing can also order by it.
	CertificateType EnumField[CertificateType, rtrSslProductCondition]
	// Features is `features`, a list of values, each an enum value. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Features EnumField[SSLProductFeature, rtrSslProductCondition]
	// Periods is `periods`, a list of values, each an integer. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Periods NumberField[int32, rtrSslProductCondition]
	// RenewFrom is `renewFrom`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	RenewFrom TextField[rtrSslProductCondition]
	// Warranty is `warranty`, an integer. The listing can also order by it.
	Warranty NumberField[int64, rtrSslProductCondition]
	// IssueTime is `issueTime`, a string. The listing can also order by it.
	IssueTime TextField[rtrSslProductCondition]
	// IncludedDomains is `includedDomains`, an integer. The listing can also order by it.
	IncludedDomains NumberField[int64, rtrSslProductCondition]
	// MaxDomains is `maxDomains`, an integer. The listing can also order by it.
	MaxDomains NumberField[int64, rtrSslProductCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrSslProductCondition]
}{
	Product:         TextField[rtrSslProductCondition]{field: "product"},
	Brand:           TextField[rtrSslProductCondition]{field: "brand"},
	Name:            TextField[rtrSslProductCondition]{field: "name"},
	ValidationType:  EnumField[SSLValidationType, rtrSslProductCondition]{field: "validationType"},
	CertificateType: EnumField[CertificateType, rtrSslProductCondition]{field: "certificateType"},
	Features:        EnumField[SSLProductFeature, rtrSslProductCondition]{field: "features"},
	Periods:         NumberField[int32, rtrSslProductCondition]{field: "periods"},
	RenewFrom:       TextField[rtrSslProductCondition]{field: "renewFrom"},
	Warranty:        NumberField[int64, rtrSslProductCondition]{field: "warranty"},
	IssueTime:       TextField[rtrSslProductCondition]{field: "issueTime"},
	IncludedDomains: NumberField[int64, rtrSslProductCondition]{field: "includedDomains"},
	MaxDomains:      NumberField[int64, rtrSslProductCondition]{field: "maxDomains"},
	Field:           rtrFilterField[rtrSslProductCondition],
}
