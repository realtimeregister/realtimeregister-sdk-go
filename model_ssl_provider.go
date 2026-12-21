// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// SSLProvider The SSL certificate provider.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type SSLProvider string

// The values of SSLProvider.
const (
	SSLProviderXolphin   SSLProvider = "XOLPHIN"
	SSLProviderSectigo   SSLProvider = "SECTIGO"
	SSLProviderDigicert  SSLProvider = "DIGICERT"
	SSLProviderDigicert2 SSLProvider = "DIGICERT_2"
	SSLProviderDigicert3 SSLProvider = "DIGICERT_3"
	SSLProviderDigicert4 SSLProvider = "DIGICERT_4"
	SSLProviderDigicert5 SSLProvider = "DIGICERT_5"
	SSLProviderMockup    SSLProvider = "MOCKUP"
	SSLProviderExternal  SSLProvider = "EXTERNAL"
)

// rtrSslProviderValues are the values of SSLProvider, in the order the api lists them.
var rtrSslProviderValues = []SSLProvider{
	"XOLPHIN",
	"SECTIGO",
	"DIGICERT",
	"DIGICERT_2",
	"DIGICERT_3",
	"DIGICERT_4",
	"DIGICERT_5",
	"MOCKUP",
	"EXTERNAL",
}

// SSLProviderValues returns the values of SSLProvider this client knows.
func SSLProviderValues() []SSLProvider {
	return append([]SSLProvider(nil), rtrSslProviderValues...)
}

func (v *SSLProvider) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("SSLProvider: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = SSLProvider(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v SSLProvider) IsValid() bool {
	for _, existing := range rtrSslProviderValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v SSLProvider) Ptr() *SSLProvider {
	return &v
}
