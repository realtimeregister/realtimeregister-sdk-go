// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// BrandCondition is a condition of listBrands, what BrandFilter builds.
type BrandCondition = Filter[rtrBrandCondition]

// rtrBrandCondition marks what belongs to listBrands.
type rtrBrandCondition struct{}

// BrandFilter is the typed filter of listBrands: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a BrandFilter. Field is the text handle
// for a name only known as text.
var BrandFilter = struct {
	// Handle is `handle`, a string. The listing can also order by it.
	Handle TextField[rtrBrandCondition]
	// Locale is `locale`, an enum value. One of `en-US`, `nl-NL`, `ko-KR`, `tr-TR`, `it-IT`, `fr-FR`, `uk-UA`, `da-DK`, `es-ES`, `pt-PT`, `de-DE`, `fi-FI`, `et-ET`, `ru-RU`, `sv-SE`, `nb-NO`, `hi-IN`, `id-ID`, `ja-JP`, `nl-BE`, `pl-PL`, `lt-LT`, `pt-BR`, `ro-RO`. The listing can also order by it.
	Locale EnumField[string, rtrBrandCondition]
	// HideOptionalTerms is `hideOptionalTerms`, a boolean. The listing can also order by it.
	HideOptionalTerms BooleanField[rtrBrandCondition]
	// Organization is `organization`, a string. The listing can also order by it.
	Organization TextField[rtrBrandCondition]
	// AddressLine is `addressLine`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	AddressLine TextField[rtrBrandCondition]
	// PostalCode is `postalCode`, a string. The listing can also order by it.
	PostalCode TextField[rtrBrandCondition]
	// City is `city`, a string. The listing can also order by it.
	City TextField[rtrBrandCondition]
	// State is `state`, a string. The listing can also order by it.
	State TextField[rtrBrandCondition]
	// Country is `country`, a string. The listing can also order by it.
	Country TextField[rtrBrandCondition]
	// ContactURL is `contactUrl`, a string. The listing can also order by it.
	ContactURL TextField[rtrBrandCondition]
	// URL is `url`, a string. The listing can also order by it.
	URL TextField[rtrBrandCondition]
	// Email is `email`, a string. The listing can also order by it.
	Email TextField[rtrBrandCondition]
	// ContactEmail is `contactEmail`, a string. The listing can also order by it.
	ContactEmail TextField[rtrBrandCondition]
	// ReplyToEmail is `replyToEmail`, a string. The listing can also order by it.
	ReplyToEmail TextField[rtrBrandCondition]
	// Voice is `voice`, a string. The listing can also order by it.
	Voice TextField[rtrBrandCondition]
	// Fax is `fax`, a string. The listing can also order by it.
	Fax TextField[rtrBrandCondition]
	// PrivacyContact is `privacyContact`, a string. The listing can also order by it.
	PrivacyContact TextField[rtrBrandCondition]
	// AbuseContact is `abuseContact`, a string. The listing can also order by it.
	AbuseContact TextField[rtrBrandCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrBrandCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrBrandCondition]
	// SPFInvalidSince is `spfInvalidSince`, a timestamp. The listing can also order by it.
	SPFInvalidSince TimeField[rtrBrandCondition]
	// DKIMInvalidSince is `dkimInvalidSince`, a timestamp. The listing can also order by it.
	DKIMInvalidSince TimeField[rtrBrandCondition]
	// DKIMSelector is `dkimSelector`, a string. The listing can also order by it.
	DKIMSelector TextField[rtrBrandCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrBrandCondition]
}{
	Handle:            TextField[rtrBrandCondition]{field: "handle"},
	Locale:            EnumField[string, rtrBrandCondition]{field: "locale"},
	HideOptionalTerms: BooleanField[rtrBrandCondition]{field: "hideOptionalTerms"},
	Organization:      TextField[rtrBrandCondition]{field: "organization"},
	AddressLine:       TextField[rtrBrandCondition]{field: "addressLine"},
	PostalCode:        TextField[rtrBrandCondition]{field: "postalCode"},
	City:              TextField[rtrBrandCondition]{field: "city"},
	State:             TextField[rtrBrandCondition]{field: "state"},
	Country:           TextField[rtrBrandCondition]{field: "country"},
	ContactURL:        TextField[rtrBrandCondition]{field: "contactUrl"},
	URL:               TextField[rtrBrandCondition]{field: "url"},
	Email:             TextField[rtrBrandCondition]{field: "email"},
	ContactEmail:      TextField[rtrBrandCondition]{field: "contactEmail"},
	ReplyToEmail:      TextField[rtrBrandCondition]{field: "replyToEmail"},
	Voice:             TextField[rtrBrandCondition]{field: "voice"},
	Fax:               TextField[rtrBrandCondition]{field: "fax"},
	PrivacyContact:    TextField[rtrBrandCondition]{field: "privacyContact"},
	AbuseContact:      TextField[rtrBrandCondition]{field: "abuseContact"},
	CreatedDate:       TimeField[rtrBrandCondition]{field: "createdDate"},
	UpdatedDate:       TimeField[rtrBrandCondition]{field: "updatedDate"},
	SPFInvalidSince:   TimeField[rtrBrandCondition]{field: "spfInvalidSince"},
	DKIMInvalidSince:  TimeField[rtrBrandCondition]{field: "dkimInvalidSince"},
	DKIMSelector:      TextField[rtrBrandCondition]{field: "dkimSelector"},
	Field:             rtrFilterField[rtrBrandCondition],
}
