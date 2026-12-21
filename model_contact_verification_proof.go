// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// ContactVerificationProof Type of document provided as proof during contact validation.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type ContactVerificationProof string

// The values of ContactVerificationProof.
const (
	ContactVerificationProofLogRecord            ContactVerificationProof = "LOG_RECORD"
	ContactVerificationProofIDCard               ContactVerificationProof = "ID_CARD"
	ContactVerificationProofPassport             ContactVerificationProof = "PASSPORT"
	ContactVerificationProofPopulationRegister   ContactVerificationProof = "POPULATION_REGISTER"
	ContactVerificationProofResidencePermit      ContactVerificationProof = "RESIDENCE_PERMIT"
	ContactVerificationProofDriversLicence       ContactVerificationProof = "DRIVERS_LICENCE"
	ContactVerificationProofCompanyRegister      ContactVerificationProof = "COMPANY_REGISTER"
	ContactVerificationProofCompanyStatement     ContactVerificationProof = "COMPANY_STATEMENT"
	ContactVerificationProofBankAccount          ContactVerificationProof = "BANK_ACCOUNT"
	ContactVerificationProofOnlinePaymentAccount ContactVerificationProof = "ONLINE_PAYMENT_ACCOUNT"
	ContactVerificationProofUtilityAccount       ContactVerificationProof = "UTILITY_ACCOUNT"
	ContactVerificationProofBankStatement        ContactVerificationProof = "BANK_STATEMENT"
	ContactVerificationProofTaxStatement         ContactVerificationProof = "TAX_STATEMENT"
	ContactVerificationProofAddressDatabase      ContactVerificationProof = "ADDRESS_DATABASE"
)

// rtrContactVerificationProofValues are the values of ContactVerificationProof, in the order the api lists them.
var rtrContactVerificationProofValues = []ContactVerificationProof{
	"LOG_RECORD",
	"ID_CARD",
	"PASSPORT",
	"POPULATION_REGISTER",
	"RESIDENCE_PERMIT",
	"DRIVERS_LICENCE",
	"COMPANY_REGISTER",
	"COMPANY_STATEMENT",
	"BANK_ACCOUNT",
	"ONLINE_PAYMENT_ACCOUNT",
	"UTILITY_ACCOUNT",
	"BANK_STATEMENT",
	"TAX_STATEMENT",
	"ADDRESS_DATABASE",
}

// ContactVerificationProofValues returns the values of ContactVerificationProof this client knows.
func ContactVerificationProofValues() []ContactVerificationProof {
	return append([]ContactVerificationProof(nil), rtrContactVerificationProofValues...)
}

func (v *ContactVerificationProof) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("ContactVerificationProof: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = ContactVerificationProof(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v ContactVerificationProof) IsValid() bool {
	for _, existing := range rtrContactVerificationProofValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v ContactVerificationProof) Ptr() *ContactVerificationProof {
	return &v
}
