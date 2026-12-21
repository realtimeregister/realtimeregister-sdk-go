// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// FinancialTransactionOrderValue is one value listFinancialTransactions sorts on, what FinancialTransactionOrder holds.
type FinancialTransactionOrderValue = Order[rtrFinancialTransactionCondition]

// FinancialTransactionOrder is how listFinancialTransactions can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a FinancialTransactionOrder.
var FinancialTransactionOrder = struct {
	// ID: By id, ascending.
	ID FinancialTransactionOrderValue
	// IDDesc: By id, descending.
	IDDesc FinancialTransactionOrderValue
	// Date: By date, ascending.
	Date FinancialTransactionOrderValue
	// DateDesc: By date, descending.
	DateDesc FinancialTransactionOrderValue
	// Amount: By amount, ascending.
	Amount FinancialTransactionOrderValue
	// AmountDesc: By amount, descending.
	AmountDesc FinancialTransactionOrderValue
	// ProcessID: By processId, ascending.
	ProcessID FinancialTransactionOrderValue
	// ProcessIDDesc: By processId, descending.
	ProcessIDDesc FinancialTransactionOrderValue
	// ProcessType: By processType, ascending.
	ProcessType FinancialTransactionOrderValue
	// ProcessTypeDesc: By processType, descending.
	ProcessTypeDesc FinancialTransactionOrderValue
	// ProcessAction: By processAction, ascending.
	ProcessAction FinancialTransactionOrderValue
	// ProcessActionDesc: By processAction, descending.
	ProcessActionDesc FinancialTransactionOrderValue
	// ProcessIdentifier: By processIdentifier, ascending.
	ProcessIdentifier FinancialTransactionOrderValue
	// ProcessIdentifierDesc: By processIdentifier, descending.
	ProcessIdentifierDesc FinancialTransactionOrderValue
	// Currency: By currency, ascending.
	Currency FinancialTransactionOrderValue
	// CurrencyDesc: By currency, descending.
	CurrencyDesc FinancialTransactionOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) FinancialTransactionOrderValue
}{
	ID:                    FinancialTransactionOrderValue{value: "id"},
	IDDesc:                FinancialTransactionOrderValue{value: "-id"},
	Date:                  FinancialTransactionOrderValue{value: "date"},
	DateDesc:              FinancialTransactionOrderValue{value: "-date"},
	Amount:                FinancialTransactionOrderValue{value: "amount"},
	AmountDesc:            FinancialTransactionOrderValue{value: "-amount"},
	ProcessID:             FinancialTransactionOrderValue{value: "processId"},
	ProcessIDDesc:         FinancialTransactionOrderValue{value: "-processId"},
	ProcessType:           FinancialTransactionOrderValue{value: "processType"},
	ProcessTypeDesc:       FinancialTransactionOrderValue{value: "-processType"},
	ProcessAction:         FinancialTransactionOrderValue{value: "processAction"},
	ProcessActionDesc:     FinancialTransactionOrderValue{value: "-processAction"},
	ProcessIdentifier:     FinancialTransactionOrderValue{value: "processIdentifier"},
	ProcessIdentifierDesc: FinancialTransactionOrderValue{value: "-processIdentifier"},
	Currency:              FinancialTransactionOrderValue{value: "currency"},
	CurrencyDesc:          FinancialTransactionOrderValue{value: "-currency"},
	FromText:              rtrOrderText[rtrFinancialTransactionCondition],
}
