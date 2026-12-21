// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ConversionCurrency is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ConversionCurrency string

// The values of ConversionCurrency.
const (
	ConversionCurrencyUsd ConversionCurrency = "USD"
	ConversionCurrencyEur ConversionCurrency = "EUR"
)

// rtrConversionCurrencyValues are the values of ConversionCurrency, in the order the api lists them.
var rtrConversionCurrencyValues = []ConversionCurrency{
	"USD",
	"EUR",
}

// ConversionCurrencyValues returns the values of ConversionCurrency this client knows.
func ConversionCurrencyValues() []ConversionCurrency {
	return append([]ConversionCurrency(nil), rtrConversionCurrencyValues...)
}

func (v *ConversionCurrency) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ConversionCurrency: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ConversionCurrency(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ConversionCurrency) IsValid() bool {
	for _, existing := range rtrConversionCurrencyValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ConversionCurrency) Ptr() *ConversionCurrency {
	return &v
}
