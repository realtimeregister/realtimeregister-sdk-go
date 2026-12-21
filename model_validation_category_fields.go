// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrValidationCategoryFields marks the values of ValidationCategoryFields, so that they fit no other selection.
type rtrValidationCategoryFields struct{}

// ValidationCategoryFieldValue is one name a selection of ValidationCategory can make, what ValidationCategoryFields holds.
type ValidationCategoryFieldValue = Field[rtrValidationCategoryFields]

// ValidationCategoryFields is what a Fields selection of ValidationCategory can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a ValidationCategoryFields.
var ValidationCategoryFields = struct {
	Name        ValidationCategoryFieldValue
	Description ValidationCategoryFieldValue
	Fields      ValidationCategoryFieldValue
	Terms       ValidationCategoryFieldValue
	MaxAge      ValidationCategoryFieldValue
	// FromText is a name only known as text.
	FromText func(text string) ValidationCategoryFieldValue
}{
	Name:        ValidationCategoryFieldValue{value: "name"},
	Description: ValidationCategoryFieldValue{value: "description"},
	Fields:      ValidationCategoryFieldValue{value: "fields"},
	Terms:       ValidationCategoryFieldValue{value: "terms"},
	MaxAge:      ValidationCategoryFieldValue{value: "maxAge"},
	FromText:    rtrFieldText[rtrValidationCategoryFields],
}
