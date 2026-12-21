// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// RefundProcessesNotificationPayload The payload of a generic Notification with eventType RefundBillableEvent
type RefundProcessesNotificationPayload struct {
	NotificationPayload
	// The refunded amount, in cents, by process ID
	RefundedAmounts map[string]int64 `json:"refundedAmounts,omitempty"`
	// The amount requested to refund, in cents
	Amount *int64 `json:"amount,omitempty"`
}

// NewRefundProcessesNotificationPayload returns a RefundProcessesNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRefundProcessesNotificationPayload() *RefundProcessesNotificationPayload {
	this := RefundProcessesNotificationPayload{}
	return &this
}

// GetRefundedAmounts returns the RefundedAmounts field value if set, zero value otherwise.
func (o *RefundProcessesNotificationPayload) GetRefundedAmounts() map[string]int64 {
	if o == nil || isNil(o.RefundedAmounts) {
		var ret map[string]int64
		return ret
	}
	return o.RefundedAmounts
}

// GetAmount returns the Amount field value if set, zero value otherwise.
func (o *RefundProcessesNotificationPayload) GetAmount() int64 {
	if o == nil || isNil(o.Amount) {
		var ret int64
		return ret
	}
	return *o.Amount
}

func (o RefundProcessesNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RefundProcessesNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.RefundedAmounts) {
		toSerialize["refundedAmounts"] = o.RefundedAmounts
	}
	if !isNil(o.Amount) {
		toSerialize["amount"] = o.Amount
	}
	return toSerialize, nil
}
