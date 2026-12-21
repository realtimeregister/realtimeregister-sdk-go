// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ValidationCategoryOrderValue is one value listValidationCategories sorts on, what ValidationCategoryOrder holds.
type ValidationCategoryOrderValue = Order[rtrValidationCategoryCondition]

// ValidationCategoryOrder is how listValidationCategories can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ValidationCategoryOrder.
var ValidationCategoryOrder = struct {
	// Name: By name, ascending.
	Name ValidationCategoryOrderValue
	// NameDesc: By name, descending.
	NameDesc ValidationCategoryOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ValidationCategoryOrderValue
}{
	Name:     ValidationCategoryOrderValue{value: "name"},
	NameDesc: ValidationCategoryOrderValue{value: "-name"},
	FromText: rtrOrderText[rtrValidationCategoryCondition],
}
