// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// NotificationCondition is a condition of listNotifications, what NotificationFilter builds.
type NotificationCondition = Filter[rtrNotificationCondition]

// rtrNotificationCondition marks what belongs to listNotifications.
type rtrNotificationCondition struct{}

// NotificationFilter is the typed filter of listNotifications: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a NotificationFilter. Field is the text handle
// for a name only known as text.
var NotificationFilter = struct {
	// EventType is `eventType`, a string. The listing can also order by it.
	EventType TextField[rtrNotificationCondition]
	// NotificationType is `notificationType`, a string. The listing can also order by it.
	NotificationType TextField[rtrNotificationCondition]
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrNotificationCondition]
	// Process is `process`, an integer. The listing can also order by it.
	Process NumberField[int64, rtrNotificationCondition]
	// FireDate is `fireDate`, a timestamp. The listing can also order by it.
	FireDate TimeField[rtrNotificationCondition]
	// ReadDate is `readDate`, a timestamp. The listing can also order by it.
	ReadDate TimeField[rtrNotificationCondition]
	// AcknowledgeDate is `acknowledgeDate`, a timestamp. The listing can also order by it.
	AcknowledgeDate TimeField[rtrNotificationCondition]
	// Message is `message`, a string. The listing can also order by it.
	Message TextField[rtrNotificationCondition]
	// Reason is `reason`, a string. The listing can also order by it.
	Reason TextField[rtrNotificationCondition]
	// IsAsync is `isAsync`, a boolean. The listing can also order by it.
	IsAsync BooleanField[rtrNotificationCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrNotificationCondition]
}{
	EventType:        TextField[rtrNotificationCondition]{field: "eventType"},
	NotificationType: TextField[rtrNotificationCondition]{field: "notificationType"},
	ID:               NumberField[int64, rtrNotificationCondition]{field: "id"},
	Process:          NumberField[int64, rtrNotificationCondition]{field: "process"},
	FireDate:         TimeField[rtrNotificationCondition]{field: "fireDate"},
	ReadDate:         TimeField[rtrNotificationCondition]{field: "readDate"},
	AcknowledgeDate:  TimeField[rtrNotificationCondition]{field: "acknowledgeDate"},
	Message:          TextField[rtrNotificationCondition]{field: "message"},
	Reason:           TextField[rtrNotificationCondition]{field: "reason"},
	IsAsync:          BooleanField[rtrNotificationCondition]{field: "isAsync"},
	Field:            rtrFilterField[rtrNotificationCondition],
}
