// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// BrandOrderValue is one value listBrands sorts on, what BrandOrder holds.
type BrandOrderValue = Order[rtrBrandCondition]

// BrandOrder is how listBrands can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a BrandOrder.
var BrandOrder = struct {
	// Handle: By handle, ascending.
	Handle BrandOrderValue
	// HandleDesc: By handle, descending.
	HandleDesc BrandOrderValue
	// Locale: By locale, ascending.
	Locale BrandOrderValue
	// LocaleDesc: By locale, descending.
	LocaleDesc BrandOrderValue
	// HideOptionalTerms: By hideOptionalTerms, ascending.
	HideOptionalTerms BrandOrderValue
	// HideOptionalTermsDesc: By hideOptionalTerms, descending.
	HideOptionalTermsDesc BrandOrderValue
	// Organization: By organization, ascending.
	Organization BrandOrderValue
	// OrganizationDesc: By organization, descending.
	OrganizationDesc BrandOrderValue
	// PostalCode: By postalCode, ascending.
	PostalCode BrandOrderValue
	// PostalCodeDesc: By postalCode, descending.
	PostalCodeDesc BrandOrderValue
	// City: By city, ascending.
	City BrandOrderValue
	// CityDesc: By city, descending.
	CityDesc BrandOrderValue
	// State: By state, ascending.
	State BrandOrderValue
	// StateDesc: By state, descending.
	StateDesc BrandOrderValue
	// Country: By country, ascending.
	Country BrandOrderValue
	// CountryDesc: By country, descending.
	CountryDesc BrandOrderValue
	// ContactURL: By contactUrl, ascending.
	ContactURL BrandOrderValue
	// ContactURLDesc: By contactUrl, descending.
	ContactURLDesc BrandOrderValue
	// URL: By url, ascending.
	URL BrandOrderValue
	// URLDesc: By url, descending.
	URLDesc BrandOrderValue
	// Email: By email, ascending.
	Email BrandOrderValue
	// EmailDesc: By email, descending.
	EmailDesc BrandOrderValue
	// ContactEmail: By contactEmail, ascending.
	ContactEmail BrandOrderValue
	// ContactEmailDesc: By contactEmail, descending.
	ContactEmailDesc BrandOrderValue
	// ReplyToEmail: By replyToEmail, ascending.
	ReplyToEmail BrandOrderValue
	// ReplyToEmailDesc: By replyToEmail, descending.
	ReplyToEmailDesc BrandOrderValue
	// Voice: By voice, ascending.
	Voice BrandOrderValue
	// VoiceDesc: By voice, descending.
	VoiceDesc BrandOrderValue
	// Fax: By fax, ascending.
	Fax BrandOrderValue
	// FaxDesc: By fax, descending.
	FaxDesc BrandOrderValue
	// PrivacyContact: By privacyContact, ascending.
	PrivacyContact BrandOrderValue
	// PrivacyContactDesc: By privacyContact, descending.
	PrivacyContactDesc BrandOrderValue
	// AbuseContact: By abuseContact, ascending.
	AbuseContact BrandOrderValue
	// AbuseContactDesc: By abuseContact, descending.
	AbuseContactDesc BrandOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate BrandOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc BrandOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate BrandOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc BrandOrderValue
	// SPFInvalidSince: By spfInvalidSince, ascending.
	SPFInvalidSince BrandOrderValue
	// SPFInvalidSinceDesc: By spfInvalidSince, descending.
	SPFInvalidSinceDesc BrandOrderValue
	// DKIMInvalidSince: By dkimInvalidSince, ascending.
	DKIMInvalidSince BrandOrderValue
	// DKIMInvalidSinceDesc: By dkimInvalidSince, descending.
	DKIMInvalidSinceDesc BrandOrderValue
	// DKIMSelector: By dkimSelector, ascending.
	DKIMSelector BrandOrderValue
	// DKIMSelectorDesc: By dkimSelector, descending.
	DKIMSelectorDesc BrandOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) BrandOrderValue
}{
	Handle:                BrandOrderValue{value: "handle"},
	HandleDesc:            BrandOrderValue{value: "-handle"},
	Locale:                BrandOrderValue{value: "locale"},
	LocaleDesc:            BrandOrderValue{value: "-locale"},
	HideOptionalTerms:     BrandOrderValue{value: "hideOptionalTerms"},
	HideOptionalTermsDesc: BrandOrderValue{value: "-hideOptionalTerms"},
	Organization:          BrandOrderValue{value: "organization"},
	OrganizationDesc:      BrandOrderValue{value: "-organization"},
	PostalCode:            BrandOrderValue{value: "postalCode"},
	PostalCodeDesc:        BrandOrderValue{value: "-postalCode"},
	City:                  BrandOrderValue{value: "city"},
	CityDesc:              BrandOrderValue{value: "-city"},
	State:                 BrandOrderValue{value: "state"},
	StateDesc:             BrandOrderValue{value: "-state"},
	Country:               BrandOrderValue{value: "country"},
	CountryDesc:           BrandOrderValue{value: "-country"},
	ContactURL:            BrandOrderValue{value: "contactUrl"},
	ContactURLDesc:        BrandOrderValue{value: "-contactUrl"},
	URL:                   BrandOrderValue{value: "url"},
	URLDesc:               BrandOrderValue{value: "-url"},
	Email:                 BrandOrderValue{value: "email"},
	EmailDesc:             BrandOrderValue{value: "-email"},
	ContactEmail:          BrandOrderValue{value: "contactEmail"},
	ContactEmailDesc:      BrandOrderValue{value: "-contactEmail"},
	ReplyToEmail:          BrandOrderValue{value: "replyToEmail"},
	ReplyToEmailDesc:      BrandOrderValue{value: "-replyToEmail"},
	Voice:                 BrandOrderValue{value: "voice"},
	VoiceDesc:             BrandOrderValue{value: "-voice"},
	Fax:                   BrandOrderValue{value: "fax"},
	FaxDesc:               BrandOrderValue{value: "-fax"},
	PrivacyContact:        BrandOrderValue{value: "privacyContact"},
	PrivacyContactDesc:    BrandOrderValue{value: "-privacyContact"},
	AbuseContact:          BrandOrderValue{value: "abuseContact"},
	AbuseContactDesc:      BrandOrderValue{value: "-abuseContact"},
	CreatedDate:           BrandOrderValue{value: "createdDate"},
	CreatedDateDesc:       BrandOrderValue{value: "-createdDate"},
	UpdatedDate:           BrandOrderValue{value: "updatedDate"},
	UpdatedDateDesc:       BrandOrderValue{value: "-updatedDate"},
	SPFInvalidSince:       BrandOrderValue{value: "spfInvalidSince"},
	SPFInvalidSinceDesc:   BrandOrderValue{value: "-spfInvalidSince"},
	DKIMInvalidSince:      BrandOrderValue{value: "dkimInvalidSince"},
	DKIMInvalidSinceDesc:  BrandOrderValue{value: "-dkimInvalidSince"},
	DKIMSelector:          BrandOrderValue{value: "dkimSelector"},
	DKIMSelectorDesc:      BrandOrderValue{value: "-dkimSelector"},
	FromText:              rtrOrderText[rtrBrandCondition],
}
