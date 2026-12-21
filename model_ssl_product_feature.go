// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// SSLProductFeature An optional feature of an SSL product.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type SSLProductFeature string

// The values of SSLProductFeature.
const (
	SSLProductFeatureReissue        SSLProductFeature = "REISSUE"
	SSLProductFeatureWildcard       SSLProductFeature = "WILDCARD"
	SSLProductFeatureWwwIncluded    SSLProductFeature = "WWW_INCLUDED"
	SSLProductFeatureNonWwwIncluded SSLProductFeature = "NON_WWW_INCLUDED"
	SSLProductFeatureOcspMustStaple SSLProductFeature = "OCSP_MUST_STAPLE"
)

// rtrSslProductFeatureValues are the values of SSLProductFeature, in the order the api lists them.
var rtrSslProductFeatureValues = []SSLProductFeature{
	"REISSUE",
	"WILDCARD",
	"WWW_INCLUDED",
	"NON_WWW_INCLUDED",
	"OCSP_MUST_STAPLE",
}

// SSLProductFeatureValues returns the values of SSLProductFeature this client knows.
func SSLProductFeatureValues() []SSLProductFeature {
	return append([]SSLProductFeature(nil), rtrSslProductFeatureValues...)
}

func (v *SSLProductFeature) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("SSLProductFeature: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = SSLProductFeature(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v SSLProductFeature) IsValid() bool {
	for _, existing := range rtrSslProductFeatureValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v SSLProductFeature) Ptr() *SSLProductFeature {
	return &v
}
