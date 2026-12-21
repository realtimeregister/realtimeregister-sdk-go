// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProcessCondition is a condition of listProcesses, what ProcessFilter builds.
type ProcessCondition = Filter[rtrProcessCondition]

// rtrProcessCondition marks what belongs to listProcesses.
type rtrProcessCondition struct{}

// ProcessFilter is the typed filter of listProcesses: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a ProcessFilter. Field is the text handle
// for a name only known as text.
var ProcessFilter = struct {
	// Status is `status`, an enum value. The listing can also order by it.
	Status EnumField[ProcessStatus, rtrProcessCondition]
	// StatusDetail is `statusDetail`, a string. The listing can also order by it.
	StatusDetail TextField[rtrProcessCondition]
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrProcessCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrProcessCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrProcessCondition]
	// StartedDate is `startedDate`, a timestamp. The listing can also order by it.
	StartedDate TimeField[rtrProcessCondition]
	// Error is `error`, a string.
	Error TextField[rtrProcessCondition]
	// Type is `type`, a string. The listing can also order by it.
	Type TextField[rtrProcessCondition]
	// Action is `action`, a string. The listing can also order by it.
	Action TextField[rtrProcessCondition]
	// Identifier is `identifier`, a string. The listing can also order by it.
	Identifier TextField[rtrProcessCondition]
	// UserLogin is `userLogin`, a string. The listing can also order by it.
	UserLogin TextField[rtrProcessCondition]
	// AccountLogin is `accountLogin`, a string. The listing can also order by it.
	AccountLogin TextField[rtrProcessCondition]
	// BillableAction is `billableAction`, a string.
	BillableAction TextField[rtrProcessCondition]
	// BillableProduct is `billableProduct`, a string.
	BillableProduct TextField[rtrProcessCondition]
	// BillableProvider is `billableProvider`, a string.
	BillableProvider TextField[rtrProcessCondition]
	// BillableQuantity is `billableQuantity`, an integer.
	BillableQuantity NumberField[int32, rtrProcessCondition]
	// Refunded is `refunded`, a boolean. The listing can also order by it.
	Refunded BooleanField[rtrProcessCondition]
	// DetailStatus is `detailStatus`, an enum value. One of `SSL_REQUIRES_ATTENTION`.
	DetailStatus EnumField[string, rtrProcessCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrProcessCondition]
}{
	Status:           EnumField[ProcessStatus, rtrProcessCondition]{field: "status"},
	StatusDetail:     TextField[rtrProcessCondition]{field: "statusDetail"},
	ID:               NumberField[int64, rtrProcessCondition]{field: "id"},
	CreatedDate:      TimeField[rtrProcessCondition]{field: "createdDate"},
	UpdatedDate:      TimeField[rtrProcessCondition]{field: "updatedDate"},
	StartedDate:      TimeField[rtrProcessCondition]{field: "startedDate"},
	Error:            TextField[rtrProcessCondition]{field: "error"},
	Type:             TextField[rtrProcessCondition]{field: "type"},
	Action:           TextField[rtrProcessCondition]{field: "action"},
	Identifier:       TextField[rtrProcessCondition]{field: "identifier"},
	UserLogin:        TextField[rtrProcessCondition]{field: "userLogin"},
	AccountLogin:     TextField[rtrProcessCondition]{field: "accountLogin"},
	BillableAction:   TextField[rtrProcessCondition]{field: "billableAction"},
	BillableProduct:  TextField[rtrProcessCondition]{field: "billableProduct"},
	BillableProvider: TextField[rtrProcessCondition]{field: "billableProvider"},
	BillableQuantity: NumberField[int32, rtrProcessCondition]{field: "billableQuantity"},
	Refunded:         BooleanField[rtrProcessCondition]{field: "refunded"},
	DetailStatus:     EnumField[string, rtrProcessCondition]{field: "detailStatus"},
	Field:            rtrFilterField[rtrProcessCondition],
}
