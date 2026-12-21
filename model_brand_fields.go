// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrBrandFields marks the values of BrandFields, so that they fit no other selection.
type rtrBrandFields struct{}

// BrandFieldValue is one name a selection of Brand can make, what BrandFields holds.
type BrandFieldValue = Field[rtrBrandFields]

// BrandFields is what a Fields selection of Brand can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a BrandFields.
var BrandFields = struct {
	Customer               BrandFieldValue
	Handle                 BrandFieldValue
	Organization           BrandFieldValue
	AddressLine            BrandFieldValue
	PostalCode             BrandFieldValue
	City                   BrandFieldValue
	State                  BrandFieldValue
	Country                BrandFieldValue
	Email                  BrandFieldValue
	ContactEmail           BrandFieldValue
	ReplyToEmail           BrandFieldValue
	ContactURL             BrandFieldValue
	URL                    BrandFieldValue
	Voice                  BrandFieldValue
	Fax                    BrandFieldValue
	PrivacyContact         BrandFieldValue
	CreatedDate            BrandFieldValue
	UpdatedDate            BrandFieldValue
	Locale                 BrandFieldValue
	AbuseContact           BrandFieldValue
	HideOptionalTerms      BrandFieldValue
	SPFInvalidSince        BrandFieldValue
	DKIMInvalidSince       BrandFieldValue
	MissingMailRecordSince BrandFieldValue
	DKIMSelector           BrandFieldValue
	// FromText is a name only known as text.
	FromText func(text string) BrandFieldValue
}{
	Customer:               BrandFieldValue{value: "customer"},
	Handle:                 BrandFieldValue{value: "handle"},
	Organization:           BrandFieldValue{value: "organization"},
	AddressLine:            BrandFieldValue{value: "addressLine"},
	PostalCode:             BrandFieldValue{value: "postalCode"},
	City:                   BrandFieldValue{value: "city"},
	State:                  BrandFieldValue{value: "state"},
	Country:                BrandFieldValue{value: "country"},
	Email:                  BrandFieldValue{value: "email"},
	ContactEmail:           BrandFieldValue{value: "contactEmail"},
	ReplyToEmail:           BrandFieldValue{value: "replyToEmail"},
	ContactURL:             BrandFieldValue{value: "contactUrl"},
	URL:                    BrandFieldValue{value: "url"},
	Voice:                  BrandFieldValue{value: "voice"},
	Fax:                    BrandFieldValue{value: "fax"},
	PrivacyContact:         BrandFieldValue{value: "privacyContact"},
	CreatedDate:            BrandFieldValue{value: "createdDate"},
	UpdatedDate:            BrandFieldValue{value: "updatedDate"},
	Locale:                 BrandFieldValue{value: "locale"},
	AbuseContact:           BrandFieldValue{value: "abuseContact"},
	HideOptionalTerms:      BrandFieldValue{value: "hideOptionalTerms"},
	SPFInvalidSince:        BrandFieldValue{value: "spfInvalidSince"},
	DKIMInvalidSince:       BrandFieldValue{value: "dkimInvalidSince"},
	MissingMailRecordSince: BrandFieldValue{value: "missingMailRecordSince"},
	DKIMSelector:           BrandFieldValue{value: "dkimSelector"},
	FromText:               rtrFieldText[rtrBrandFields],
}
