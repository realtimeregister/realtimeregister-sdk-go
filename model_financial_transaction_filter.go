// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// FinancialTransactionCondition is a condition of listFinancialTransactions, what FinancialTransactionFilter builds.
type FinancialTransactionCondition = Filter[rtrFinancialTransactionCondition]

// rtrFinancialTransactionCondition marks what belongs to listFinancialTransactions.
type rtrFinancialTransactionCondition struct{}

// FinancialTransactionFilter is the typed filter of listFinancialTransactions: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a FinancialTransactionFilter. Field is the text handle
// for a name only known as text.
var FinancialTransactionFilter = struct {
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrFinancialTransactionCondition]
	// Date is `date`, a timestamp. The listing can also order by it.
	Date TimeField[rtrFinancialTransactionCondition]
	// Amount is `amount`, an integer. The listing can also order by it.
	Amount NumberField[int64, rtrFinancialTransactionCondition]
	// ProcessID is `processId`, an integer. The listing can also order by it.
	ProcessID NumberField[int64, rtrFinancialTransactionCondition]
	// ProcessType is `processType`, a string. The listing can also order by it.
	ProcessType TextField[rtrFinancialTransactionCondition]
	// ProcessAction is `processAction`, a string. The listing can also order by it.
	ProcessAction TextField[rtrFinancialTransactionCondition]
	// ProcessIdentifier is `processIdentifier`, a string. The listing can also order by it.
	ProcessIdentifier TextField[rtrFinancialTransactionCondition]
	// BillableAmount is `billableAmount`, a list of values, each an integer. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	BillableAmount NumberField[int64, rtrFinancialTransactionCondition]
	// BillableProduct is `billableProduct`, a string.
	BillableProduct TextField[rtrFinancialTransactionCondition]
	// BillableAction is `billableAction`, a string.
	BillableAction TextField[rtrFinancialTransactionCondition]
	// BillableProviderName is `billableProviderName`, a string.
	BillableProviderName TextField[rtrFinancialTransactionCondition]
	// Currency is `currency`, a string. The listing can also order by it.
	Currency TextField[rtrFinancialTransactionCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrFinancialTransactionCondition]
}{
	ID:                   NumberField[int64, rtrFinancialTransactionCondition]{field: "id"},
	Date:                 TimeField[rtrFinancialTransactionCondition]{field: "date"},
	Amount:               NumberField[int64, rtrFinancialTransactionCondition]{field: "amount"},
	ProcessID:            NumberField[int64, rtrFinancialTransactionCondition]{field: "processId"},
	ProcessType:          TextField[rtrFinancialTransactionCondition]{field: "processType"},
	ProcessAction:        TextField[rtrFinancialTransactionCondition]{field: "processAction"},
	ProcessIdentifier:    TextField[rtrFinancialTransactionCondition]{field: "processIdentifier"},
	BillableAmount:       NumberField[int64, rtrFinancialTransactionCondition]{field: "billableAmount"},
	BillableProduct:      TextField[rtrFinancialTransactionCondition]{field: "billableProduct"},
	BillableAction:       TextField[rtrFinancialTransactionCondition]{field: "billableAction"},
	BillableProviderName: TextField[rtrFinancialTransactionCondition]{field: "billableProviderName"},
	Currency:             TextField[rtrFinancialTransactionCondition]{field: "currency"},
	Field:                rtrFilterField[rtrFinancialTransactionCondition],
}
