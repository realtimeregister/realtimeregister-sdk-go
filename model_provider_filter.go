// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProviderCondition is a condition of listProviders, what ProviderFilter builds.
type ProviderCondition = Filter[rtrProviderCondition]

// rtrProviderCondition marks what belongs to listProviders.
type rtrProviderCondition struct{}

// ProviderFilter is the typed filter of listProviders: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ProviderFilter. Field is the text handle
// for a name only known as text.
var ProviderFilter = struct {
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrProviderCondition]
	// ProviderType is `providerType`, an enum value. The listing can also order by it.
	ProviderType EnumField[ProviderType, rtrProviderCondition]
	// Tlds is `tlds`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Tlds TextField[rtrProviderCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrProviderCondition]
}{
	Name:         TextField[rtrProviderCondition]{field: "name"},
	ProviderType: EnumField[ProviderType, rtrProviderCondition]{field: "providerType"},
	Tlds:         TextField[rtrProviderCondition]{field: "tlds"},
	Field:        rtrFilterField[rtrProviderCondition],
}
