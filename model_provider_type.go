// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ProviderType Type of external provider.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ProviderType string

// The values of ProviderType.
const (
	ProviderTypeRegistry    ProviderType = "REGISTRY"
	ProviderTypeSSLProvider ProviderType = "SSL_PROVIDER"
	ProviderTypeDNSProvider ProviderType = "DNS_PROVIDER"
	ProviderTypeSitelock    ProviderType = "SITELOCK"
)

// rtrProviderTypeValues are the values of ProviderType, in the order the api lists them.
var rtrProviderTypeValues = []ProviderType{
	"REGISTRY",
	"SSL_PROVIDER",
	"DNS_PROVIDER",
	"SITELOCK",
}

// ProviderTypeValues returns the values of ProviderType this client knows.
func ProviderTypeValues() []ProviderType {
	return append([]ProviderType(nil), rtrProviderTypeValues...)
}

func (v *ProviderType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ProviderType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ProviderType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ProviderType) IsValid() bool {
	for _, existing := range rtrProviderTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ProviderType) Ptr() *ProviderType {
	return &v
}
