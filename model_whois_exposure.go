// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// WhoisExposure Indication of the data publicly exposed over whois, port 43 and web:
//   - `NONE` - No registrant data is exposed
//   - `LIMITED` - Part of the registrant data is exposed
//   - `FULL` - All registrant data is exposed
//   - `UNKNOWN` - The exposure is not known
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type WhoisExposure string

// The values of WhoisExposure.
const (
	WhoisExposureNone    WhoisExposure = "NONE"
	WhoisExposureLimited WhoisExposure = "LIMITED"
	WhoisExposureFull    WhoisExposure = "FULL"
	WhoisExposureUnknown WhoisExposure = "UNKNOWN"
)

// rtrWhoisExposureValues are the values of WhoisExposure, in the order the api lists them.
var rtrWhoisExposureValues = []WhoisExposure{
	"NONE",
	"LIMITED",
	"FULL",
	"UNKNOWN",
}

// WhoisExposureValues returns the values of WhoisExposure this client knows.
func WhoisExposureValues() []WhoisExposure {
	return append([]WhoisExposure(nil), rtrWhoisExposureValues...)
}

func (v *WhoisExposure) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("WhoisExposure: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = WhoisExposure(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v WhoisExposure) IsValid() bool {
	for _, existing := range rtrWhoisExposureValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v WhoisExposure) Ptr() *WhoisExposure {
	return &v
}
