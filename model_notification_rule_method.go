// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// NotificationRuleMethod is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type NotificationRuleMethod string

// The values of NotificationRuleMethod.
const (
	NotificationRuleMethodQueue   NotificationRuleMethod = "QUEUE"
	NotificationRuleMethodEmail   NotificationRuleMethod = "EMAIL"
	NotificationRuleMethodWebhook NotificationRuleMethod = "WEBHOOK"
)

// rtrNotificationRuleMethodValues are the values of NotificationRuleMethod, in the order the api lists them.
var rtrNotificationRuleMethodValues = []NotificationRuleMethod{
	"QUEUE",
	"EMAIL",
	"WEBHOOK",
}

// NotificationRuleMethodValues returns the values of NotificationRuleMethod this client knows.
func NotificationRuleMethodValues() []NotificationRuleMethod {
	return append([]NotificationRuleMethod(nil), rtrNotificationRuleMethodValues...)
}

func (v *NotificationRuleMethod) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("NotificationRuleMethod: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = NotificationRuleMethod(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v NotificationRuleMethod) IsValid() bool {
	for _, existing := range rtrNotificationRuleMethodValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v NotificationRuleMethod) Ptr() *NotificationRuleMethod {
	return &v
}
