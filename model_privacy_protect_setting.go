// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// PrivacyProtectSetting is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type PrivacyProtectSetting string

// The values of PrivacyProtectSetting.
const (
	PrivacyProtectSettingDisabled PrivacyProtectSetting = "DISABLED"
	PrivacyProtectSettingWhenFree PrivacyProtectSetting = "WHEN_FREE"
	PrivacyProtectSettingEnabled  PrivacyProtectSetting = "ENABLED"
)

// rtrPrivacyProtectSettingValues are the values of PrivacyProtectSetting, in the order the api lists them.
var rtrPrivacyProtectSettingValues = []PrivacyProtectSetting{
	"DISABLED",
	"WHEN_FREE",
	"ENABLED",
}

// PrivacyProtectSettingValues returns the values of PrivacyProtectSetting this client knows.
func PrivacyProtectSettingValues() []PrivacyProtectSetting {
	return append([]PrivacyProtectSetting(nil), rtrPrivacyProtectSettingValues...)
}

func (v *PrivacyProtectSetting) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("PrivacyProtectSetting: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = PrivacyProtectSetting(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v PrivacyProtectSetting) IsValid() bool {
	for _, existing := range rtrPrivacyProtectSettingValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v PrivacyProtectSetting) Ptr() *PrivacyProtectSetting {
	return &v
}
