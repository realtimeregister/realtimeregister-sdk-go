// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrHostFields marks the values of HostFields, so that they fit no other selection.
type rtrHostFields struct{}

// HostFieldValue is one name a selection of Host can make, what HostFields holds.
type HostFieldValue = Field[rtrHostFields]

// HostFields is what a Fields selection of Host can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a HostFields.
var HostFields = struct {
	HostName    HostFieldValue
	CreatedDate HostFieldValue
	UpdatedDate HostFieldValue
	Addresses   HostFieldValue
	// FromText is a name only known as text.
	FromText func(text string) HostFieldValue
}{
	HostName:    HostFieldValue{value: "hostName"},
	CreatedDate: HostFieldValue{value: "createdDate"},
	UpdatedDate: HostFieldValue{value: "updatedDate"},
	Addresses:   HostFieldValue{value: "addresses"},
	FromText:    rtrFieldText[rtrHostFields],
}
