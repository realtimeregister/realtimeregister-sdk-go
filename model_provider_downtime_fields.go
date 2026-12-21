// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrProviderDowntimeFields marks the values of ProviderDowntimeFields, so that they fit no other selection.
type rtrProviderDowntimeFields struct{}

// ProviderDowntimeFieldValue is one name a selection of ProviderDowntime can make, what ProviderDowntimeFields holds.
type ProviderDowntimeFieldValue = Field[rtrProviderDowntimeFields]

// ProviderDowntimeFields is what a Fields selection of ProviderDowntime can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a ProviderDowntimeFields.
var ProviderDowntimeFields = struct {
	ID        ProviderDowntimeFieldValue
	Provider  ProviderDowntimeFieldValue
	StartDate ProviderDowntimeFieldValue
	EndDate   ProviderDowntimeFieldValue
	Reason    ProviderDowntimeFieldValue
	// FromText is a name only known as text.
	FromText func(text string) ProviderDowntimeFieldValue
}{
	ID:        ProviderDowntimeFieldValue{value: "id"},
	Provider:  ProviderDowntimeFieldValue{value: "provider"},
	StartDate: ProviderDowntimeFieldValue{value: "startDate"},
	EndDate:   ProviderDowntimeFieldValue{value: "endDate"},
	Reason:    ProviderDowntimeFieldValue{value: "reason"},
	FromText:  rtrFieldText[rtrProviderDowntimeFields],
}
