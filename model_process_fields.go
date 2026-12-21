// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrProcessFields marks the values of ProcessFields, so that they fit no other selection.
type rtrProcessFields struct{}

// ProcessFieldValue is one name a selection of Process can make, what ProcessFields holds.
type ProcessFieldValue = Field[rtrProcessFields]

// ProcessFields is what a Fields selection of Process can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a ProcessFields.
var ProcessFields = struct {
	Reservation  ProcessFieldValue
	Transaction  ProcessFieldValue
	Refund       ProcessFieldValue
	Command      ProcessFieldValue
	ID           ProcessFieldValue
	User         ProcessFieldValue
	Customer     ProcessFieldValue
	Status       ProcessFieldValue
	CreatedDate  ProcessFieldValue
	UpdatedDate  ProcessFieldValue
	StartedDate  ProcessFieldValue
	Type         ProcessFieldValue
	Identifier   ProcessFieldValue
	Action       ProcessFieldValue
	ResumeTypes  ProcessFieldValue
	Billables    ProcessFieldValue
	Error        ProcessFieldValue
	StatusDetail ProcessFieldValue
	CommandType  ProcessFieldValue
	// FromText is a name only known as text.
	FromText func(text string) ProcessFieldValue
}{
	Reservation:  ProcessFieldValue{value: "reservation"},
	Transaction:  ProcessFieldValue{value: "transaction"},
	Refund:       ProcessFieldValue{value: "refund"},
	Command:      ProcessFieldValue{value: "command"},
	ID:           ProcessFieldValue{value: "id"},
	User:         ProcessFieldValue{value: "user"},
	Customer:     ProcessFieldValue{value: "customer"},
	Status:       ProcessFieldValue{value: "status"},
	CreatedDate:  ProcessFieldValue{value: "createdDate"},
	UpdatedDate:  ProcessFieldValue{value: "updatedDate"},
	StartedDate:  ProcessFieldValue{value: "startedDate"},
	Type:         ProcessFieldValue{value: "type"},
	Identifier:   ProcessFieldValue{value: "identifier"},
	Action:       ProcessFieldValue{value: "action"},
	ResumeTypes:  ProcessFieldValue{value: "resumeTypes"},
	Billables:    ProcessFieldValue{value: "billables"},
	Error:        ProcessFieldValue{value: "error"},
	StatusDetail: ProcessFieldValue{value: "statusDetail"},
	CommandType:  ProcessFieldValue{value: "commandType"},
	FromText:     rtrFieldText[rtrProcessFields],
}
