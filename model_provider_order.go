// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProviderOrderValue is one value listProviders sorts on, what ProviderOrder holds.
type ProviderOrderValue = Order[rtrProviderCondition]

// ProviderOrder is how listProviders can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ProviderOrder.
var ProviderOrder = struct {
	// Name: By name, ascending.
	Name ProviderOrderValue
	// NameDesc: By name, descending.
	NameDesc ProviderOrderValue
	// ProviderType: By providerType, ascending.
	ProviderType ProviderOrderValue
	// ProviderTypeDesc: By providerType, descending.
	ProviderTypeDesc ProviderOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ProviderOrderValue
}{
	Name:             ProviderOrderValue{value: "name"},
	NameDesc:         ProviderOrderValue{value: "-name"},
	ProviderType:     ProviderOrderValue{value: "providerType"},
	ProviderTypeDesc: ProviderOrderValue{value: "-providerType"},
	FromText:         rtrOrderText[rtrProviderCondition],
}
