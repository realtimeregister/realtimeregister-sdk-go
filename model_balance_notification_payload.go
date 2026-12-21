// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// BalanceNotificationPayload The payload of a generic Notification with eventType ProviderBalanceEvent
type BalanceNotificationPayload struct {
	NotificationPayload
	// The balance of each registry account
	Balances []BalanceEntry `json:"balances,omitempty"`
}

// NewBalanceNotificationPayload returns a BalanceNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBalanceNotificationPayload() *BalanceNotificationPayload {
	this := BalanceNotificationPayload{}
	return &this
}

// GetBalances returns the Balances field value if set, zero value otherwise.
func (o *BalanceNotificationPayload) GetBalances() []BalanceEntry {
	if o == nil || isNil(o.Balances) {
		var ret []BalanceEntry
		return ret
	}
	return o.Balances
}

func (o BalanceNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BalanceNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.Balances) {
		toSerialize["balances"] = o.Balances
	}
	return toSerialize, nil
}
