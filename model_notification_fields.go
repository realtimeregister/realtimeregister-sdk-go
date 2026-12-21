// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrNotificationFields marks the values of NotificationFields, so that they fit no other selection.
type rtrNotificationFields struct{}

// NotificationFieldValue is one name a selection of Notification can make, what NotificationFields holds.
type NotificationFieldValue = Field[rtrNotificationFields]

// NotificationFields is what a Fields selection of Notification can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a NotificationFields.
var NotificationFields = struct {
	ID                NotificationFieldValue
	FireDate          NotificationFieldValue
	ReadDate          NotificationFieldValue
	AcknowledgeDate   NotificationFieldValue
	DeliveryDate      NotificationFieldValue
	Message           NotificationFieldValue
	Reason            NotificationFieldValue
	Customer          NotificationFieldValue
	Process           NotificationFieldValue
	Payload           NotificationFieldValue
	EventType         NotificationFieldValue
	StatusDetail      NotificationFieldValue
	NotificationType  NotificationFieldValue
	IsAsync           NotificationFieldValue
	ProcessIdentifier NotificationFieldValue
	ProcessType       NotificationFieldValue
	// FromText is a name only known as text.
	FromText func(text string) NotificationFieldValue
}{
	ID:                NotificationFieldValue{value: "id"},
	FireDate:          NotificationFieldValue{value: "fireDate"},
	ReadDate:          NotificationFieldValue{value: "readDate"},
	AcknowledgeDate:   NotificationFieldValue{value: "acknowledgeDate"},
	DeliveryDate:      NotificationFieldValue{value: "deliveryDate"},
	Message:           NotificationFieldValue{value: "message"},
	Reason:            NotificationFieldValue{value: "reason"},
	Customer:          NotificationFieldValue{value: "customer"},
	Process:           NotificationFieldValue{value: "process"},
	Payload:           NotificationFieldValue{value: "payload"},
	EventType:         NotificationFieldValue{value: "eventType"},
	StatusDetail:      NotificationFieldValue{value: "statusDetail"},
	NotificationType:  NotificationFieldValue{value: "notificationType"},
	IsAsync:           NotificationFieldValue{value: "isAsync"},
	ProcessIdentifier: NotificationFieldValue{value: "processIdentifier"},
	ProcessType:       NotificationFieldValue{value: "processType"},
	FromText:          rtrFieldText[rtrNotificationFields],
}
