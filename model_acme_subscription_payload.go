// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// ACMESubscriptionPayload An ACME subscription in an expiry report
type ACMESubscriptionPayload struct {
	// The ID of the subscription
	ID *int64 `json:"id,omitempty"`
	// The end of the validity period of the subscription
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The product of the subscription
	Product *string `json:"product,omitempty"`
	// The domain names the subscription covers
	Domains []string `json:"domains,omitempty"`
}

// NewACMESubscriptionPayload returns a ACMESubscriptionPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMESubscriptionPayload() *ACMESubscriptionPayload {
	this := ACMESubscriptionPayload{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *ACMESubscriptionPayload) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *ACMESubscriptionPayload) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetProduct returns the Product field value if set, zero value otherwise.
func (o *ACMESubscriptionPayload) GetProduct() string {
	if o == nil || isNil(o.Product) {
		var ret string
		return ret
	}
	return *o.Product
}

// GetDomains returns the Domains field value if set, zero value otherwise.
func (o *ACMESubscriptionPayload) GetDomains() []string {
	if o == nil || isNil(o.Domains) {
		var ret []string
		return ret
	}
	return o.Domains
}

func (o ACMESubscriptionPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMESubscriptionPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.Product) {
		toSerialize["product"] = o.Product
	}
	if !isNil(o.Domains) {
		toSerialize["domains"] = o.Domains
	}
	return toSerialize, nil
}
