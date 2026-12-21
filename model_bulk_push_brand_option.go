// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// BulkPushBrandOption is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type BulkPushBrandOption string

// The values of BulkPushBrandOption.
const (
	BulkPushBrandOptionCopyWithPrefix                BulkPushBrandOption = "COPY_WITH_PREFIX"
	BulkPushBrandOptionCopyWithoutPrefix             BulkPushBrandOption = "COPY_WITHOUT_PREFIX"
	BulkPushBrandOptionUseSpecificBrandForAllDomains BulkPushBrandOption = "USE_SPECIFIC_BRAND_FOR_ALL_DOMAINS"
)

// rtrBulkPushBrandOptionValues are the values of BulkPushBrandOption, in the order the api lists them.
var rtrBulkPushBrandOptionValues = []BulkPushBrandOption{
	"COPY_WITH_PREFIX",
	"COPY_WITHOUT_PREFIX",
	"USE_SPECIFIC_BRAND_FOR_ALL_DOMAINS",
}

// BulkPushBrandOptionValues returns the values of BulkPushBrandOption this client knows.
func BulkPushBrandOptionValues() []BulkPushBrandOption {
	return append([]BulkPushBrandOption(nil), rtrBulkPushBrandOptionValues...)
}

func (v *BulkPushBrandOption) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("BulkPushBrandOption: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = BulkPushBrandOption(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v BulkPushBrandOption) IsValid() bool {
	for _, existing := range rtrBulkPushBrandOptionValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v BulkPushBrandOption) Ptr() *BulkPushBrandOption {
	return &v
}
