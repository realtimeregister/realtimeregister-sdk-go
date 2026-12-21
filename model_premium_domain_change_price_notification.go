// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// PremiumDomainChangePriceNotification A notification that the renewal price of a premium domain changed
type PremiumDomainChangePriceNotification struct {
	DomainNotification
	// The new renewal price of the domain, in cents
	Price int64 `json:"price"`
	// The currency of the price
	Currency *string `json:"currency,omitempty"`
}

type _PremiumDomainChangePriceNotification PremiumDomainChangePriceNotification

// NewPremiumDomainChangePriceNotification returns a PremiumDomainChangePriceNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPremiumDomainChangePriceNotification(price int64, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool, domainName string, subjectStatus string) *PremiumDomainChangePriceNotification {
	this := PremiumDomainChangePriceNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.DomainName = domainName
	this.SubjectStatus = subjectStatus
	this.Price = price
	return &this
}

// GetPrice returns the Price field value
func (o *PremiumDomainChangePriceNotification) GetPrice() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.Price
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *PremiumDomainChangePriceNotification) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

func (o PremiumDomainChangePriceNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o PremiumDomainChangePriceNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedDomainNotification, errDomainNotification := json.Marshal(o.DomainNotification)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	errDomainNotification = json.Unmarshal([]byte(serializedDomainNotification), &toSerialize)
	if errDomainNotification != nil {
		return map[string]interface{}{}, errDomainNotification
	}
	toSerialize["price"] = o.Price
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	return toSerialize, nil
}

func (o *PremiumDomainChangePriceNotification) UnmarshalJSON(data []byte) (err error) {
	// _PremiumDomainChangePriceNotification embeds DomainNotification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = PremiumDomainChangePriceNotification{}
	if err = rtrUnmarshal(data, &o.DomainNotification); err != nil {
		return err
	}
	var own struct {
		Price    int64   `json:"price"`
		Currency *string `json:"currency,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Price = own.Price
	o.Currency = own.Currency
	return nil
}
