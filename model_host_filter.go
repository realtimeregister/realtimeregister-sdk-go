// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// HostCondition is a condition of listHosts, what HostFilter builds.
type HostCondition = Filter[rtrHostCondition]

// rtrHostCondition marks what belongs to listHosts.
type rtrHostCondition struct{}

// HostFilter is the typed filter of listHosts: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a HostFilter. Field is the text handle
// for a name only known as text.
var HostFilter = struct {
	// HostName is `hostName`, a string. The listing can also order by it.
	HostName TextField[rtrHostCondition]
	// Domain is `domain`, a string. The listing can also order by it.
	Domain TextField[rtrHostCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrHostCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrHostCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrHostCondition]
}{
	HostName:    TextField[rtrHostCondition]{field: "hostName"},
	Domain:      TextField[rtrHostCondition]{field: "domain"},
	CreatedDate: TimeField[rtrHostCondition]{field: "createdDate"},
	UpdatedDate: TimeField[rtrHostCondition]{field: "updatedDate"},
	Field:       rtrFilterField[rtrHostCondition],
}
