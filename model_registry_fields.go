// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrRegistryFields marks the values of RegistryFields, so that they fit no other selection.
type rtrRegistryFields struct{}

// RegistryFieldValue is one name a selection of Registry can make, what RegistryFields holds.
type RegistryFieldValue = Field[rtrRegistryFields]

// RegistryFields is what a Fields selection of Registry can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a RegistryFields.
var RegistryFields = struct {
	Name         RegistryFieldValue
	ProviderType RegistryFieldValue
	Tlds         RegistryFieldValue
	// FromText is a name only known as text.
	FromText func(text string) RegistryFieldValue
}{
	Name:         RegistryFieldValue{value: "name"},
	ProviderType: RegistryFieldValue{value: "providerType"},
	Tlds:         RegistryFieldValue{value: "tlds"},
	FromText:     rtrFieldText[rtrRegistryFields],
}
