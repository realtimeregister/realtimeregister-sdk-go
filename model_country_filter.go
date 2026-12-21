// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// CountryCondition is a condition of listCountries, what CountryFilter builds.
type CountryCondition = Filter[rtrCountryCondition]

// rtrCountryCondition marks what belongs to listCountries.
type rtrCountryCondition struct{}

// CountryFilter is the typed filter of listCountries: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a CountryFilter. Field is the text handle
// for a name only known as text.
var CountryFilter = struct {
	// Code is `code`, a string. The listing can also order by it.
	Code TextField[rtrCountryCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrCountryCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrCountryCondition]
}{
	Code:  TextField[rtrCountryCondition]{field: "code"},
	Name:  TextField[rtrCountryCondition]{field: "name"},
	Field: rtrFilterField[rtrCountryCondition],
}
