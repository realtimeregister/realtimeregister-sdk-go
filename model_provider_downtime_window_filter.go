// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProviderDowntimeWindowCondition is a condition of listProviderDowntimeWindows, what ProviderDowntimeWindowFilter builds.
type ProviderDowntimeWindowCondition = Filter[rtrProviderDowntimeWindowCondition]

// rtrProviderDowntimeWindowCondition marks what belongs to listProviderDowntimeWindows.
type rtrProviderDowntimeWindowCondition struct{}

// ProviderDowntimeWindowFilter is the typed filter of listProviderDowntimeWindows: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ProviderDowntimeWindowFilter. Field is the text handle
// for a name only known as text.
var ProviderDowntimeWindowFilter = struct {
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrProviderDowntimeWindowCondition]
	// StartDate is `startDate`, a timestamp. The listing can also order by it.
	StartDate TimeField[rtrProviderDowntimeWindowCondition]
	// EndDate is `endDate`, a timestamp. The listing can also order by it.
	EndDate TimeField[rtrProviderDowntimeWindowCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrProviderDowntimeWindowCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrProviderDowntimeWindowCondition]
}{
	ID:        NumberField[int64, rtrProviderDowntimeWindowCondition]{field: "id"},
	StartDate: TimeField[rtrProviderDowntimeWindowCondition]{field: "startDate"},
	EndDate:   TimeField[rtrProviderDowntimeWindowCondition]{field: "endDate"},
	Name:      TextField[rtrProviderDowntimeWindowCondition]{field: "name"},
	Field:     rtrFilterField[rtrProviderDowntimeWindowCondition],
}
