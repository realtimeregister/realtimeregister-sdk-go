// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// TLDFeature A feature supported for the TLD:
//   - `CREATE` - Create is supported for the TLD
//   - `RENEW` - Explicit renew is supported by the registry. For registries that do not support explicit renewal we allow domains to be renewed up to one month in advance of expiry.
//   - `TRANSFER` - Transfer is supported for the TLD
//   - `RESTORE` - Restore is supported for the TLD
//   - `UPDATE` - Update is supported for the TLD
//   - `PRIVACY_PROTECT` - Privacy protect is supported for the TLD
//   - `PUSH_TRANSFER` - Push transfer is supported for the TLD
//   - `LOCAL_CONTACT` - A local contact is available for the TLD
//   - `REGISTRY_LOCK` - Registry lock is supported for the TLD
//   - `DELETE` - Delete is supported for the TLD
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type TLDFeature string

// The values of TLDFeature.
const (
	TLDFeatureCreate         TLDFeature = "CREATE"
	TLDFeatureRenew          TLDFeature = "RENEW"
	TLDFeatureTransfer       TLDFeature = "TRANSFER"
	TLDFeatureRestore        TLDFeature = "RESTORE"
	TLDFeatureUpdate         TLDFeature = "UPDATE"
	TLDFeaturePrivacyProtect TLDFeature = "PRIVACY_PROTECT"
	TLDFeaturePushTransfer   TLDFeature = "PUSH_TRANSFER"
	TLDFeatureLocalContact   TLDFeature = "LOCAL_CONTACT"
	TLDFeatureRegistryLock   TLDFeature = "REGISTRY_LOCK"
	TLDFeatureDelete         TLDFeature = "DELETE"
)

// rtrTldFeatureValues are the values of TLDFeature, in the order the api lists them.
var rtrTldFeatureValues = []TLDFeature{
	"CREATE",
	"RENEW",
	"TRANSFER",
	"RESTORE",
	"UPDATE",
	"PRIVACY_PROTECT",
	"PUSH_TRANSFER",
	"LOCAL_CONTACT",
	"REGISTRY_LOCK",
	"DELETE",
}

// TLDFeatureValues returns the values of TLDFeature this client knows.
func TLDFeatureValues() []TLDFeature {
	return append([]TLDFeature(nil), rtrTldFeatureValues...)
}

func (v *TLDFeature) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("TLDFeature: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = TLDFeature(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v TLDFeature) IsValid() bool {
	for _, existing := range rtrTldFeatureValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v TLDFeature) Ptr() *TLDFeature {
	return &v
}
