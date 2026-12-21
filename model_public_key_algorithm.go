// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// PublicKeyAlgorithm Public key algorithm for DNSSEC key data.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type PublicKeyAlgorithm string

// The values of PublicKeyAlgorithm.
const (
	PublicKeyAlgorithmRsa   PublicKeyAlgorithm = "RSA"
	PublicKeyAlgorithmEcdsa PublicKeyAlgorithm = "ECDSA"
)

// rtrPublicKeyAlgorithmValues are the values of PublicKeyAlgorithm, in the order the api lists them.
var rtrPublicKeyAlgorithmValues = []PublicKeyAlgorithm{
	"RSA",
	"ECDSA",
}

// PublicKeyAlgorithmValues returns the values of PublicKeyAlgorithm this client knows.
func PublicKeyAlgorithmValues() []PublicKeyAlgorithm {
	return append([]PublicKeyAlgorithm(nil), rtrPublicKeyAlgorithmValues...)
}

func (v *PublicKeyAlgorithm) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("PublicKeyAlgorithm: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = PublicKeyAlgorithm(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v PublicKeyAlgorithm) IsValid() bool {
	for _, existing := range rtrPublicKeyAlgorithmValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v PublicKeyAlgorithm) Ptr() *PublicKeyAlgorithm {
	return &v
}
