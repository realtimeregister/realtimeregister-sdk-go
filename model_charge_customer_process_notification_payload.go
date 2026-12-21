// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// ChargeCustomerProcessNotificationPayload The payload of a generic Notification with eventType ChargeCustomerEvent
type ChargeCustomerProcessNotificationPayload struct {
	NotificationPayload
	// The currency of the charge
	Currency *string `json:"currency,omitempty"`
	// The billables charged
	Billables []QuoteBillable `json:"billables,omitempty"`
	// The currencies of the accounts that have a negative balance after the charge
	NegativeCurrencies []string `json:"negativeCurrencies,omitempty"`
	// The total of the charge, in cents
	Total *int64 `json:"total,omitempty"`
	// Whether an account has a negative balance after the charge
	AccountNegativeAfterCharge *bool `json:"accountNegativeAfterCharge,omitempty"`
}

// NewChargeCustomerProcessNotificationPayload returns a ChargeCustomerProcessNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewChargeCustomerProcessNotificationPayload() *ChargeCustomerProcessNotificationPayload {
	this := ChargeCustomerProcessNotificationPayload{}
	return &this
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *ChargeCustomerProcessNotificationPayload) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *ChargeCustomerProcessNotificationPayload) GetBillables() []QuoteBillable {
	if o == nil || isNil(o.Billables) {
		var ret []QuoteBillable
		return ret
	}
	return o.Billables
}

// GetNegativeCurrencies returns the NegativeCurrencies field value if set, zero value otherwise.
func (o *ChargeCustomerProcessNotificationPayload) GetNegativeCurrencies() []string {
	if o == nil || isNil(o.NegativeCurrencies) {
		var ret []string
		return ret
	}
	return o.NegativeCurrencies
}

// GetTotal returns the Total field value if set, zero value otherwise.
func (o *ChargeCustomerProcessNotificationPayload) GetTotal() int64 {
	if o == nil || isNil(o.Total) {
		var ret int64
		return ret
	}
	return *o.Total
}

// GetAccountNegativeAfterCharge returns the AccountNegativeAfterCharge field value if set, zero value otherwise.
func (o *ChargeCustomerProcessNotificationPayload) GetAccountNegativeAfterCharge() bool {
	if o == nil || isNil(o.AccountNegativeAfterCharge) {
		var ret bool
		return ret
	}
	return *o.AccountNegativeAfterCharge
}

func (o ChargeCustomerProcessNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ChargeCustomerProcessNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.NegativeCurrencies) {
		toSerialize["negativeCurrencies"] = o.NegativeCurrencies
	}
	if !isNil(o.Total) {
		toSerialize["total"] = o.Total
	}
	if !isNil(o.AccountNegativeAfterCharge) {
		toSerialize["accountNegativeAfterCharge"] = o.AccountNegativeAfterCharge
	}
	return toSerialize, nil
}
