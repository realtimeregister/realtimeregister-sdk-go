// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseFinancialTransaction A financial transaction
//
// The shape a `fields` selection answers with: FinancialTransaction with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full FinancialTransaction and its guarantees back.
type SparseFinancialTransaction struct {
	// The transaction ID
	ID *int64 `json:"id,omitempty"`
	// The date the transaction was executed
	Date *time.Time `json:"date,omitempty"`
	// The value of the transaction, in cents
	Amount *int64 `json:"amount,omitempty"`
	// The process ID
	ProcessID *int64 `json:"processId,omitempty"`
	// The currency of the transaction
	Currency *string `json:"currency,omitempty"`
	// The customer the transaction belongs to
	Customer *string `json:"customer,omitempty"`
	// The action performed on the entity this process relates to (e.g. "create", "update", ...), left out when the process is not known, as for top-ups
	ProcessAction *string `json:"processAction,omitempty"`
	// The type of entity this process relates to (e.g. "domain", "contact", ...), left out when the process is not known, as for top-ups
	ProcessType *string `json:"processType,omitempty"`
	// The identifier of entity this process relates to (e.g. the domain name or contact handle), left out when the process is not known, as for top-ups
	ProcessIdentifier *string `json:"processIdentifier,omitempty"`
	// The products billed in this transaction
	Billables []TransactionBillable `json:"billables,omitempty"`
	// Account charges made for this transaction, map of currency and amount in cents
	ChargesPerAccount map[string]int64 `json:"chargesPerAccount,omitempty"`
}

// NewSparseFinancialTransaction returns a SparseFinancialTransaction with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseFinancialTransaction() *SparseFinancialTransaction {
	this := SparseFinancialTransaction{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetDate returns the Date field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetDate() time.Time {
	if o == nil || isNil(o.Date) {
		var ret time.Time
		return ret
	}
	return *o.Date
}

// GetAmount returns the Amount field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetAmount() int64 {
	if o == nil || isNil(o.Amount) {
		var ret int64
		return ret
	}
	return *o.Amount
}

// GetProcessID returns the ProcessID field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetProcessID() int64 {
	if o == nil || isNil(o.ProcessID) {
		var ret int64
		return ret
	}
	return *o.ProcessID
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetProcessAction returns the ProcessAction field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetProcessAction() string {
	if o == nil || isNil(o.ProcessAction) {
		var ret string
		return ret
	}
	return *o.ProcessAction
}

// GetProcessType returns the ProcessType field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetProcessType() string {
	if o == nil || isNil(o.ProcessType) {
		var ret string
		return ret
	}
	return *o.ProcessType
}

// GetProcessIdentifier returns the ProcessIdentifier field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetProcessIdentifier() string {
	if o == nil || isNil(o.ProcessIdentifier) {
		var ret string
		return ret
	}
	return *o.ProcessIdentifier
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetBillables() []TransactionBillable {
	if o == nil || isNil(o.Billables) {
		var ret []TransactionBillable
		return ret
	}
	return o.Billables
}

// GetChargesPerAccount returns the ChargesPerAccount field value if set, zero value otherwise.
func (o *SparseFinancialTransaction) GetChargesPerAccount() map[string]int64 {
	if o == nil || isNil(o.ChargesPerAccount) {
		var ret map[string]int64
		return ret
	}
	return o.ChargesPerAccount
}

func (o SparseFinancialTransaction) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseFinancialTransaction) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.Date) {
		toSerialize["date"] = o.Date
	}
	if !isNil(o.Amount) {
		toSerialize["amount"] = o.Amount
	}
	if !isNil(o.ProcessID) {
		toSerialize["processId"] = o.ProcessID
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.ProcessAction) {
		toSerialize["processAction"] = o.ProcessAction
	}
	if !isNil(o.ProcessType) {
		toSerialize["processType"] = o.ProcessType
	}
	if !isNil(o.ProcessIdentifier) {
		toSerialize["processIdentifier"] = o.ProcessIdentifier
	}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.ChargesPerAccount) {
		toSerialize["chargesPerAccount"] = o.ChargesPerAccount
	}
	return toSerialize, nil
}
