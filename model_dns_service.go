// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// DNSService The DNS service
// BASIC: Basic, free DNS
// PREMIUM: Premium DNS
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type DNSService string

// The values of DNSService.
const (
	DNSServiceBasic   DNSService = "BASIC"
	DNSServicePremium DNSService = "PREMIUM"
)

// rtrDnsServiceValues are the values of DNSService, in the order the api lists them.
var rtrDnsServiceValues = []DNSService{
	"BASIC",
	"PREMIUM",
}

// DNSServiceValues returns the values of DNSService this client knows.
func DNSServiceValues() []DNSService {
	return append([]DNSService(nil), rtrDnsServiceValues...)
}

func (v *DNSService) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("DNSService: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = DNSService(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v DNSService) IsValid() bool {
	for _, existing := range rtrDnsServiceValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v DNSService) Ptr() *DNSService {
	return &v
}
