// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// ProcessOrderValue is one value listProcesses sorts on, what ProcessOrder holds.
type ProcessOrderValue = Order[rtrProcessCondition]

// ProcessOrder is how listProcesses can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a ProcessOrder.
var ProcessOrder = struct {
	// Status: By status, ascending.
	Status ProcessOrderValue
	// StatusDesc: By status, descending.
	StatusDesc ProcessOrderValue
	// StatusDetail: By statusDetail, ascending.
	StatusDetail ProcessOrderValue
	// StatusDetailDesc: By statusDetail, descending.
	StatusDetailDesc ProcessOrderValue
	// ID: By id, ascending.
	ID ProcessOrderValue
	// IDDesc: By id, descending.
	IDDesc ProcessOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate ProcessOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc ProcessOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate ProcessOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc ProcessOrderValue
	// StartedDate: By startedDate, ascending.
	StartedDate ProcessOrderValue
	// StartedDateDesc: By startedDate, descending.
	StartedDateDesc ProcessOrderValue
	// Type: By type, ascending.
	Type ProcessOrderValue
	// TypeDesc: By type, descending.
	TypeDesc ProcessOrderValue
	// Action: By action, ascending.
	Action ProcessOrderValue
	// ActionDesc: By action, descending.
	ActionDesc ProcessOrderValue
	// Identifier: By identifier, ascending.
	Identifier ProcessOrderValue
	// IdentifierDesc: By identifier, descending.
	IdentifierDesc ProcessOrderValue
	// UserLogin: By userLogin, ascending.
	UserLogin ProcessOrderValue
	// UserLoginDesc: By userLogin, descending.
	UserLoginDesc ProcessOrderValue
	// AccountLogin: By accountLogin, ascending.
	AccountLogin ProcessOrderValue
	// AccountLoginDesc: By accountLogin, descending.
	AccountLoginDesc ProcessOrderValue
	// Refunded: By refunded, ascending.
	Refunded ProcessOrderValue
	// RefundedDesc: By refunded, descending.
	RefundedDesc ProcessOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) ProcessOrderValue
}{
	Status:           ProcessOrderValue{value: "status"},
	StatusDesc:       ProcessOrderValue{value: "-status"},
	StatusDetail:     ProcessOrderValue{value: "statusDetail"},
	StatusDetailDesc: ProcessOrderValue{value: "-statusDetail"},
	ID:               ProcessOrderValue{value: "id"},
	IDDesc:           ProcessOrderValue{value: "-id"},
	CreatedDate:      ProcessOrderValue{value: "createdDate"},
	CreatedDateDesc:  ProcessOrderValue{value: "-createdDate"},
	UpdatedDate:      ProcessOrderValue{value: "updatedDate"},
	UpdatedDateDesc:  ProcessOrderValue{value: "-updatedDate"},
	StartedDate:      ProcessOrderValue{value: "startedDate"},
	StartedDateDesc:  ProcessOrderValue{value: "-startedDate"},
	Type:             ProcessOrderValue{value: "type"},
	TypeDesc:         ProcessOrderValue{value: "-type"},
	Action:           ProcessOrderValue{value: "action"},
	ActionDesc:       ProcessOrderValue{value: "-action"},
	Identifier:       ProcessOrderValue{value: "identifier"},
	IdentifierDesc:   ProcessOrderValue{value: "-identifier"},
	UserLogin:        ProcessOrderValue{value: "userLogin"},
	UserLoginDesc:    ProcessOrderValue{value: "-userLogin"},
	AccountLogin:     ProcessOrderValue{value: "accountLogin"},
	AccountLoginDesc: ProcessOrderValue{value: "-accountLogin"},
	Refunded:         ProcessOrderValue{value: "refunded"},
	RefundedDesc:     ProcessOrderValue{value: "-refunded"},
	FromText:         rtrOrderText[rtrProcessCondition],
}
