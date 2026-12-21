// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ProviderNotificationObjectType The type of the object
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ProviderNotificationObjectType string

// The values of ProviderNotificationObjectType.
const (
	ProviderNotificationObjectTypeDomain            ProviderNotificationObjectType = "domain"
	ProviderNotificationObjectTypeHost              ProviderNotificationObjectType = "host"
	ProviderNotificationObjectTypeContactAtRegistry ProviderNotificationObjectType = "contact at registry"
)

// rtrProviderNotificationObjectTypeValues are the values of ProviderNotificationObjectType, in the order the api lists them.
var rtrProviderNotificationObjectTypeValues = []ProviderNotificationObjectType{
	"domain",
	"host",
	"contact at registry",
}

// ProviderNotificationObjectTypeValues returns the values of ProviderNotificationObjectType this client knows.
func ProviderNotificationObjectTypeValues() []ProviderNotificationObjectType {
	return append([]ProviderNotificationObjectType(nil), rtrProviderNotificationObjectTypeValues...)
}

func (v *ProviderNotificationObjectType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ProviderNotificationObjectType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ProviderNotificationObjectType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ProviderNotificationObjectType) IsValid() bool {
	for _, existing := range rtrProviderNotificationObjectTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ProviderNotificationObjectType) Ptr() *ProviderNotificationObjectType {
	return &v
}
