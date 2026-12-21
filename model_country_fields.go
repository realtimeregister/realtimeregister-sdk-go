// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrCountryFields marks the values of CountryFields, so that they fit no other selection.
type rtrCountryFields struct{}

// CountryFieldValue is one name a selection of Country can make, what CountryFields holds.
type CountryFieldValue = Field[rtrCountryFields]

// CountryFields is what a Fields selection of Country can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a CountryFields.
var CountryFields = struct {
	PostalCodePattern CountryFieldValue
	PostalCodeExample CountryFieldValue
	Code              CountryFieldValue
	Name              CountryFieldValue
	// FromText is a name only known as text.
	FromText func(text string) CountryFieldValue
}{
	PostalCodePattern: CountryFieldValue{value: "postalCodePattern"},
	PostalCodeExample: CountryFieldValue{value: "postalCodeExample"},
	Code:              CountryFieldValue{value: "code"},
	Name:              CountryFieldValue{value: "name"},
	FromText:          rtrFieldText[rtrCountryFields],
}
