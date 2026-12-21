// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// PaymentMethod is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type PaymentMethod string

// The values of PaymentMethod.
const (
	PaymentMethodIdeal           PaymentMethod = "IDEAL"
	PaymentMethodPaypal          PaymentMethod = "PAYPAL"
	PaymentMethodVisa            PaymentMethod = "VISA"
	PaymentMethodMastercard      PaymentMethod = "MASTERCARD"
	PaymentMethodAmericanExpress PaymentMethod = "AMERICAN_EXPRESS"
	PaymentMethodBankTransfer    PaymentMethod = "BANK_TRANSFER"
)

// rtrPaymentMethodValues are the values of PaymentMethod, in the order the api lists them.
var rtrPaymentMethodValues = []PaymentMethod{
	"IDEAL",
	"PAYPAL",
	"VISA",
	"MASTERCARD",
	"AMERICAN_EXPRESS",
	"BANK_TRANSFER",
}

// PaymentMethodValues returns the values of PaymentMethod this client knows.
func PaymentMethodValues() []PaymentMethod {
	return append([]PaymentMethod(nil), rtrPaymentMethodValues...)
}

func (v *PaymentMethod) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("PaymentMethod: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = PaymentMethod(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v PaymentMethod) IsValid() bool {
	for _, existing := range rtrPaymentMethodValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v PaymentMethod) Ptr() *PaymentMethod {
	return &v
}
