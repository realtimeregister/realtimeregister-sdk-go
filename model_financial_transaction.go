// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// FinancialTransaction A financial transaction
type FinancialTransaction struct {
	// The transaction ID
	ID int64 `json:"id"`
	// The date the transaction was executed
	Date time.Time `json:"date"`
	// The value of the transaction, in cents
	Amount int64 `json:"amount"`
	// The process ID
	ProcessID int64 `json:"processId"`
	// The currency of the transaction
	Currency string `json:"currency"`
	// The customer the transaction belongs to
	Customer string `json:"customer"`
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

type _FinancialTransaction FinancialTransaction

// NewFinancialTransaction returns a FinancialTransaction with the properties the api requires, and no
// other: a property left unset is not sent.
func NewFinancialTransaction(iD int64, date time.Time, amount int64, processID int64, currency string, customer string) *FinancialTransaction {
	this := FinancialTransaction{}
	this.ID = iD
	this.Date = date
	this.Amount = amount
	this.ProcessID = processID
	this.Currency = currency
	this.Customer = customer
	return &this
}

// GetID returns the ID field value
func (o *FinancialTransaction) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetDate returns the Date field value
func (o *FinancialTransaction) GetDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Date
}

// GetAmount returns the Amount field value
func (o *FinancialTransaction) GetAmount() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Amount
}

// GetProcessID returns the ProcessID field value
func (o *FinancialTransaction) GetProcessID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ProcessID
}

// GetCurrency returns the Currency field value
func (o *FinancialTransaction) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Currency
}

// GetCustomer returns the Customer field value
func (o *FinancialTransaction) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetProcessAction returns the ProcessAction field value if set, zero value otherwise.
func (o *FinancialTransaction) GetProcessAction() string {
	if o == nil || isNil(o.ProcessAction) {
		var ret string
		return ret
	}
	return *o.ProcessAction
}

// GetProcessType returns the ProcessType field value if set, zero value otherwise.
func (o *FinancialTransaction) GetProcessType() string {
	if o == nil || isNil(o.ProcessType) {
		var ret string
		return ret
	}
	return *o.ProcessType
}

// GetProcessIdentifier returns the ProcessIdentifier field value if set, zero value otherwise.
func (o *FinancialTransaction) GetProcessIdentifier() string {
	if o == nil || isNil(o.ProcessIdentifier) {
		var ret string
		return ret
	}
	return *o.ProcessIdentifier
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *FinancialTransaction) GetBillables() []TransactionBillable {
	if o == nil || isNil(o.Billables) {
		var ret []TransactionBillable
		return ret
	}
	return o.Billables
}

// GetChargesPerAccount returns the ChargesPerAccount field value if set, zero value otherwise.
func (o *FinancialTransaction) GetChargesPerAccount() map[string]int64 {
	if o == nil || isNil(o.ChargesPerAccount) {
		var ret map[string]int64
		return ret
	}
	return o.ChargesPerAccount
}

func (o FinancialTransaction) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o FinancialTransaction) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["date"] = o.Date
	toSerialize["amount"] = o.Amount
	toSerialize["processId"] = o.ProcessID
	toSerialize["currency"] = o.Currency
	toSerialize["customer"] = o.Customer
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

func (o *FinancialTransaction) UnmarshalJSON(data []byte) (err error) {
	varFinancialTransaction := _FinancialTransaction{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varFinancialTransaction)

	if err != nil {
		return err
	}

	*o = FinancialTransaction(varFinancialTransaction)

	return err
}
