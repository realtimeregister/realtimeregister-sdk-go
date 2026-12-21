// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ContactCondition is a condition of listContacts, what ContactFilter builds.
type ContactCondition = Filter[rtrContactCondition]

// rtrContactCondition marks what belongs to listContacts.
type rtrContactCondition struct{}

// ContactFilter is the typed filter of listContacts: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ContactFilter. Field is the text handle
// for a name only known as text.
var ContactFilter = struct {
	// AddressLine is `addressLine`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	AddressLine TextField[rtrContactCondition]
	// Handle is `handle`, a string. The listing can also order by it.
	Handle TextField[rtrContactCondition]
	// Organization is `organization`, a string. The listing can also order by it.
	Organization TextField[rtrContactCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrContactCondition]
	// PostalCode is `postalCode`, a string. The listing can also order by it.
	PostalCode TextField[rtrContactCondition]
	// City is `city`, a string. The listing can also order by it.
	City TextField[rtrContactCondition]
	// State is `state`, a string. The listing can also order by it.
	State TextField[rtrContactCondition]
	// Country is `country`, a string. The listing can also order by it.
	Country TextField[rtrContactCondition]
	// Registries is `registries`, a string.
	Registries TextField[rtrContactCondition]
	// Email is `email`, a string. The listing can also order by it.
	Email TextField[rtrContactCondition]
	// Voice is `voice`, a string. The listing can also order by it.
	Voice TextField[rtrContactCondition]
	// Fax is `fax`, a string. The listing can also order by it.
	Fax TextField[rtrContactCondition]
	// Brand is `brand`, a string. The listing can also order by it.
	Brand TextField[rtrContactCondition]
	// Validation is `validation`, a string.
	Validation TextField[rtrContactCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrContactCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrContactCondition]
	// DisclosedFields is `disclosedFields`, a list of values, each an enum value. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	DisclosedFields EnumField[DisclosedField, rtrContactCondition]
	// VerificationClaims is `verificationClaims`, a list of values, each an enum value. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	VerificationClaims EnumField[ContactVerificationClaim, rtrContactCondition]
	// VerificationSource is `verificationSource`, a string.
	VerificationSource TextField[rtrContactCondition]
	// VerificationDate is `verificationDate`, a timestamp.
	VerificationDate TimeField[rtrContactCondition]
	// VerificationMethod is `verificationMethod`, an enum value.
	VerificationMethod EnumField[ContactVerificationMethod, rtrContactCondition]
	// VerificationProof is `verificationProof`, an enum value.
	VerificationProof EnumField[ContactVerificationProof, rtrContactCondition]
	// VerificationExternalID is `verificationExternalId`, a string.
	VerificationExternalID TextField[rtrContactCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrContactCondition]
}{
	AddressLine:            TextField[rtrContactCondition]{field: "addressLine"},
	Handle:                 TextField[rtrContactCondition]{field: "handle"},
	Organization:           TextField[rtrContactCondition]{field: "organization"},
	Name:                   TextField[rtrContactCondition]{field: "name"},
	PostalCode:             TextField[rtrContactCondition]{field: "postalCode"},
	City:                   TextField[rtrContactCondition]{field: "city"},
	State:                  TextField[rtrContactCondition]{field: "state"},
	Country:                TextField[rtrContactCondition]{field: "country"},
	Registries:             TextField[rtrContactCondition]{field: "registries"},
	Email:                  TextField[rtrContactCondition]{field: "email"},
	Voice:                  TextField[rtrContactCondition]{field: "voice"},
	Fax:                    TextField[rtrContactCondition]{field: "fax"},
	Brand:                  TextField[rtrContactCondition]{field: "brand"},
	Validation:             TextField[rtrContactCondition]{field: "validation"},
	CreatedDate:            TimeField[rtrContactCondition]{field: "createdDate"},
	UpdatedDate:            TimeField[rtrContactCondition]{field: "updatedDate"},
	DisclosedFields:        EnumField[DisclosedField, rtrContactCondition]{field: "disclosedFields"},
	VerificationClaims:     EnumField[ContactVerificationClaim, rtrContactCondition]{field: "verificationClaims"},
	VerificationSource:     TextField[rtrContactCondition]{field: "verificationSource"},
	VerificationDate:       TimeField[rtrContactCondition]{field: "verificationDate"},
	VerificationMethod:     EnumField[ContactVerificationMethod, rtrContactCondition]{field: "verificationMethod"},
	VerificationProof:      EnumField[ContactVerificationProof, rtrContactCondition]{field: "verificationProof"},
	VerificationExternalID: TextField[rtrContactCondition]{field: "verificationExternalId"},
	Field:                  rtrFilterField[rtrContactCondition],
}
