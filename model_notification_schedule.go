// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// NotificationSchedule is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type NotificationSchedule string

// The values of NotificationSchedule.
const (
	NotificationScheduleDaily   NotificationSchedule = "DAILY"
	NotificationScheduleWeekly  NotificationSchedule = "WEEKLY"
	NotificationScheduleMonthly NotificationSchedule = "MONTHLY"
)

// rtrNotificationScheduleValues are the values of NotificationSchedule, in the order the api lists them.
var rtrNotificationScheduleValues = []NotificationSchedule{
	"DAILY",
	"WEEKLY",
	"MONTHLY",
}

// NotificationScheduleValues returns the values of NotificationSchedule this client knows.
func NotificationScheduleValues() []NotificationSchedule {
	return append([]NotificationSchedule(nil), rtrNotificationScheduleValues...)
}

func (v *NotificationSchedule) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("NotificationSchedule: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = NotificationSchedule(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v NotificationSchedule) IsValid() bool {
	for _, existing := range rtrNotificationScheduleValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v NotificationSchedule) Ptr() *NotificationSchedule {
	return &v
}
