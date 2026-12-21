// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// NotificationOrderValue is one value listNotifications sorts on, what NotificationOrder holds.
type NotificationOrderValue = Order[rtrNotificationCondition]

// NotificationOrder is how listNotifications can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a NotificationOrder.
var NotificationOrder = struct {
	// EventType: By eventType, ascending.
	EventType NotificationOrderValue
	// EventTypeDesc: By eventType, descending.
	EventTypeDesc NotificationOrderValue
	// NotificationType: By notificationType, ascending.
	NotificationType NotificationOrderValue
	// NotificationTypeDesc: By notificationType, descending.
	NotificationTypeDesc NotificationOrderValue
	// ID: By id, ascending.
	ID NotificationOrderValue
	// IDDesc: By id, descending.
	IDDesc NotificationOrderValue
	// Process: By process, ascending.
	Process NotificationOrderValue
	// ProcessDesc: By process, descending.
	ProcessDesc NotificationOrderValue
	// FireDate: By fireDate, ascending.
	FireDate NotificationOrderValue
	// FireDateDesc: By fireDate, descending.
	FireDateDesc NotificationOrderValue
	// ReadDate: By readDate, ascending.
	ReadDate NotificationOrderValue
	// ReadDateDesc: By readDate, descending.
	ReadDateDesc NotificationOrderValue
	// AcknowledgeDate: By acknowledgeDate, ascending.
	AcknowledgeDate NotificationOrderValue
	// AcknowledgeDateDesc: By acknowledgeDate, descending.
	AcknowledgeDateDesc NotificationOrderValue
	// Message: By message, ascending.
	Message NotificationOrderValue
	// MessageDesc: By message, descending.
	MessageDesc NotificationOrderValue
	// Reason: By reason, ascending.
	Reason NotificationOrderValue
	// ReasonDesc: By reason, descending.
	ReasonDesc NotificationOrderValue
	// IsAsync: By isAsync, ascending.
	IsAsync NotificationOrderValue
	// IsAsyncDesc: By isAsync, descending.
	IsAsyncDesc NotificationOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) NotificationOrderValue
}{
	EventType:            NotificationOrderValue{value: "eventType"},
	EventTypeDesc:        NotificationOrderValue{value: "-eventType"},
	NotificationType:     NotificationOrderValue{value: "notificationType"},
	NotificationTypeDesc: NotificationOrderValue{value: "-notificationType"},
	ID:                   NotificationOrderValue{value: "id"},
	IDDesc:               NotificationOrderValue{value: "-id"},
	Process:              NotificationOrderValue{value: "process"},
	ProcessDesc:          NotificationOrderValue{value: "-process"},
	FireDate:             NotificationOrderValue{value: "fireDate"},
	FireDateDesc:         NotificationOrderValue{value: "-fireDate"},
	ReadDate:             NotificationOrderValue{value: "readDate"},
	ReadDateDesc:         NotificationOrderValue{value: "-readDate"},
	AcknowledgeDate:      NotificationOrderValue{value: "acknowledgeDate"},
	AcknowledgeDateDesc:  NotificationOrderValue{value: "-acknowledgeDate"},
	Message:              NotificationOrderValue{value: "message"},
	MessageDesc:          NotificationOrderValue{value: "-message"},
	Reason:               NotificationOrderValue{value: "reason"},
	ReasonDesc:           NotificationOrderValue{value: "-reason"},
	IsAsync:              NotificationOrderValue{value: "isAsync"},
	IsAsyncDesc:          NotificationOrderValue{value: "-isAsync"},
	FromText:             rtrOrderText[rtrNotificationCondition],
}
