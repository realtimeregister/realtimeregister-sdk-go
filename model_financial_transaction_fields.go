// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrFinancialTransactionFields marks the values of FinancialTransactionFields, so that they fit no other selection.
type rtrFinancialTransactionFields struct{}

// FinancialTransactionFieldValue is one name a selection of FinancialTransaction can make, what FinancialTransactionFields holds.
type FinancialTransactionFieldValue = Field[rtrFinancialTransactionFields]

// FinancialTransactionFields is what a Fields selection of FinancialTransaction can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a FinancialTransactionFields.
var FinancialTransactionFields = struct {
	ID                FinancialTransactionFieldValue
	Date              FinancialTransactionFieldValue
	Amount            FinancialTransactionFieldValue
	ProcessID         FinancialTransactionFieldValue
	Currency          FinancialTransactionFieldValue
	Customer          FinancialTransactionFieldValue
	ProcessAction     FinancialTransactionFieldValue
	ProcessType       FinancialTransactionFieldValue
	ProcessIdentifier FinancialTransactionFieldValue
	Billables         FinancialTransactionFieldValue
	ChargesPerAccount FinancialTransactionFieldValue
	// FromText is a name only known as text.
	FromText func(text string) FinancialTransactionFieldValue
}{
	ID:                FinancialTransactionFieldValue{value: "id"},
	Date:              FinancialTransactionFieldValue{value: "date"},
	Amount:            FinancialTransactionFieldValue{value: "amount"},
	ProcessID:         FinancialTransactionFieldValue{value: "processId"},
	Currency:          FinancialTransactionFieldValue{value: "currency"},
	Customer:          FinancialTransactionFieldValue{value: "customer"},
	ProcessAction:     FinancialTransactionFieldValue{value: "processAction"},
	ProcessType:       FinancialTransactionFieldValue{value: "processType"},
	ProcessIdentifier: FinancialTransactionFieldValue{value: "processIdentifier"},
	Billables:         FinancialTransactionFieldValue{value: "billables"},
	ChargesPerAccount: FinancialTransactionFieldValue{value: "chargesPerAccount"},
	FromText:          rtrFieldText[rtrFinancialTransactionFields],
}
