// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// CountryOrderValue is one value listCountries sorts on, what CountryOrder holds.
type CountryOrderValue = Order[rtrCountryCondition]

// CountryOrder is how listCountries can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a CountryOrder.
var CountryOrder = struct {
	// Code: By code, ascending.
	Code CountryOrderValue
	// CodeDesc: By code, descending.
	CodeDesc CountryOrderValue
	// Name: By name, ascending.
	Name CountryOrderValue
	// NameDesc: By name, descending.
	NameDesc CountryOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) CountryOrderValue
}{
	Code:     CountryOrderValue{value: "code"},
	CodeDesc: CountryOrderValue{value: "-code"},
	Name:     CountryOrderValue{value: "name"},
	NameDesc: CountryOrderValue{value: "-name"},
	FromText: rtrOrderText[rtrCountryCondition],
}
