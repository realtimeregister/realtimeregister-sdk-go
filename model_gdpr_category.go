// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// GDPRCategory Categorization specific to GDPR compliance:
//   - `EU_BASED` - The registry is based in the EU
//   - `ADEQUACY` - The registry is in a country with an adequacy decision
//   - `DATA_EXPORT` - Data is exported outside the EU
//   - `UNKNOWN` - The category is not known
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type GDPRCategory string

// The values of GDPRCategory.
const (
	GDPRCategoryEuBased    GDPRCategory = "EU_BASED"
	GDPRCategoryAdequacy   GDPRCategory = "ADEQUACY"
	GDPRCategoryDataExport GDPRCategory = "DATA_EXPORT"
	GDPRCategoryUnknown    GDPRCategory = "UNKNOWN"
)

// rtrGdprCategoryValues are the values of GDPRCategory, in the order the api lists them.
var rtrGdprCategoryValues = []GDPRCategory{
	"EU_BASED",
	"ADEQUACY",
	"DATA_EXPORT",
	"UNKNOWN",
}

// GDPRCategoryValues returns the values of GDPRCategory this client knows.
func GDPRCategoryValues() []GDPRCategory {
	return append([]GDPRCategory(nil), rtrGdprCategoryValues...)
}

func (v *GDPRCategory) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("GDPRCategory: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = GDPRCategory(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v GDPRCategory) IsValid() bool {
	for _, existing := range rtrGdprCategoryValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v GDPRCategory) Ptr() *GDPRCategory {
	return &v
}
