// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProviderDowntimeWindowOrderValue is one value listProviderDowntimeWindows sorts on, what ProviderDowntimeWindowOrder holds.
type ProviderDowntimeWindowOrderValue = Order[rtrProviderDowntimeWindowCondition]

// ProviderDowntimeWindowOrder is how listProviderDowntimeWindows can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ProviderDowntimeWindowOrder.
var ProviderDowntimeWindowOrder = struct {
	// ID: By id, ascending.
	ID ProviderDowntimeWindowOrderValue
	// IDDesc: By id, descending.
	IDDesc ProviderDowntimeWindowOrderValue
	// StartDate: By startDate, ascending.
	StartDate ProviderDowntimeWindowOrderValue
	// StartDateDesc: By startDate, descending.
	StartDateDesc ProviderDowntimeWindowOrderValue
	// EndDate: By endDate, ascending.
	EndDate ProviderDowntimeWindowOrderValue
	// EndDateDesc: By endDate, descending.
	EndDateDesc ProviderDowntimeWindowOrderValue
	// Name: By name, ascending.
	Name ProviderDowntimeWindowOrderValue
	// NameDesc: By name, descending.
	NameDesc ProviderDowntimeWindowOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ProviderDowntimeWindowOrderValue
}{
	ID:            ProviderDowntimeWindowOrderValue{value: "id"},
	IDDesc:        ProviderDowntimeWindowOrderValue{value: "-id"},
	StartDate:     ProviderDowntimeWindowOrderValue{value: "startDate"},
	StartDateDesc: ProviderDowntimeWindowOrderValue{value: "-startDate"},
	EndDate:       ProviderDowntimeWindowOrderValue{value: "endDate"},
	EndDateDesc:   ProviderDowntimeWindowOrderValue{value: "-endDate"},
	Name:          ProviderDowntimeWindowOrderValue{value: "name"},
	NameDesc:      ProviderDowntimeWindowOrderValue{value: "-name"},
	FromText:      rtrOrderText[rtrProviderDowntimeWindowCondition],
}
