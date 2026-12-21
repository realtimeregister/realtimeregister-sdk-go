// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ValidationCategoryCondition is a condition of listValidationCategories, what ValidationCategoryFilter builds.
type ValidationCategoryCondition = Filter[rtrValidationCategoryCondition]

// rtrValidationCategoryCondition marks what belongs to listValidationCategories.
type rtrValidationCategoryCondition struct{}

// ValidationCategoryFilter is the typed filter of listValidationCategories: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ValidationCategoryFilter. Field is the text handle
// for a name only known as text.
var ValidationCategoryFilter = struct {
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrValidationCategoryCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrValidationCategoryCondition]
}{
	Name:  TextField[rtrValidationCategoryCondition]{field: "name"},
	Field: rtrFilterField[rtrValidationCategoryCondition],
}
