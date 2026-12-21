// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ACMESubscriptionNotification A notification about an ACME subscription
type ACMESubscriptionNotification struct {
	Notification
	// The provider of the subscription
	Provider *string `json:"provider,omitempty"`
	// The validation type of the subscription
	ValidationType SSLValidationType `json:"validationType"`
	// The product of the subscription
	Product string `json:"product"`
	// The end of the validity period of the subscription
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The ID of the subscription
	SubscriptionID *int64 `json:"subscriptionId,omitempty"`
}

type _AcmeSubscriptionNotification ACMESubscriptionNotification

// NewACMESubscriptionNotification returns a ACMESubscriptionNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMESubscriptionNotification(validationType SSLValidationType, product string, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *ACMESubscriptionNotification {
	this := ACMESubscriptionNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.ValidationType = validationType
	this.Product = product
	return &this
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *ACMESubscriptionNotification) GetProvider() string {
	if o == nil || isNil(o.Provider) {
		var ret string
		return ret
	}
	return *o.Provider
}

// GetValidationType returns the ValidationType field value
func (o *ACMESubscriptionNotification) GetValidationType() SSLValidationType {
	if o == nil {
		var ret SSLValidationType
		return ret
	}

	return o.ValidationType
}

// GetProduct returns the Product field value
func (o *ACMESubscriptionNotification) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *ACMESubscriptionNotification) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetSubscriptionID returns the SubscriptionID field value if set, zero value otherwise.
func (o *ACMESubscriptionNotification) GetSubscriptionID() int64 {
	if o == nil || isNil(o.SubscriptionID) {
		var ret int64
		return ret
	}
	return *o.SubscriptionID
}

func (o ACMESubscriptionNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMESubscriptionNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	toSerialize["validationType"] = o.ValidationType
	toSerialize["product"] = o.Product
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.SubscriptionID) {
		toSerialize["subscriptionId"] = o.SubscriptionID
	}
	return toSerialize, nil
}

func (o *ACMESubscriptionNotification) UnmarshalJSON(data []byte) (err error) {
	// _AcmeSubscriptionNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = ACMESubscriptionNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Provider       *string           `json:"provider,omitempty"`
		ValidationType SSLValidationType `json:"validationType"`
		Product        string            `json:"product"`
		ExpiryDate     *time.Time        `json:"expiryDate,omitempty"`
		SubscriptionID *int64            `json:"subscriptionId,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Provider = own.Provider
	o.ValidationType = own.ValidationType
	o.Product = own.Product
	o.ExpiryDate = own.ExpiryDate
	o.SubscriptionID = own.SubscriptionID
	return nil
}
