// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CheckDomainResponse Response of a domain availability check.
type CheckDomainResponse struct {
	// Indicates whether the domain name is available
	Available bool `json:"available"`
	// If not available, the reason why the domain name is not available
	Reason *string `json:"reason,omitempty"`
	// Indicates whether the domain name is premium
	Premium *bool `json:"premium,omitempty"`
	// The price for the action (if available create otherwise transfer) for the premium domain, in cents
	Price *int64 `json:"price,omitempty"`
	// The price for the action renew for the premium domain, in cents
	RenewPrice *int64 `json:"renewPrice,omitempty"`
	// The currency for the action for the premium domain
	Currency *string `json:"currency,omitempty"`
}

type _CheckDomainResponse CheckDomainResponse

// NewCheckDomainResponse returns a CheckDomainResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCheckDomainResponse(available bool) *CheckDomainResponse {
	this := CheckDomainResponse{}
	this.Available = available
	return &this
}

// GetAvailable returns the Available field value
func (o *CheckDomainResponse) GetAvailable() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Available
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *CheckDomainResponse) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetPremium returns the Premium field value if set, zero value otherwise.
func (o *CheckDomainResponse) GetPremium() bool {
	if o == nil || isNil(o.Premium) {
		var ret bool
		return ret
	}
	return *o.Premium
}

// GetPrice returns the Price field value if set, zero value otherwise.
func (o *CheckDomainResponse) GetPrice() int64 {
	if o == nil || isNil(o.Price) {
		var ret int64
		return ret
	}
	return *o.Price
}

// GetRenewPrice returns the RenewPrice field value if set, zero value otherwise.
func (o *CheckDomainResponse) GetRenewPrice() int64 {
	if o == nil || isNil(o.RenewPrice) {
		var ret int64
		return ret
	}
	return *o.RenewPrice
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *CheckDomainResponse) GetCurrency() string {
	if o == nil || isNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

func (o CheckDomainResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CheckDomainResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["available"] = o.Available
	if !isNil(o.Reason) {
		toSerialize["reason"] = o.Reason
	}
	if !isNil(o.Premium) {
		toSerialize["premium"] = o.Premium
	}
	if !isNil(o.Price) {
		toSerialize["price"] = o.Price
	}
	if !isNil(o.RenewPrice) {
		toSerialize["renewPrice"] = o.RenewPrice
	}
	if !isNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	return toSerialize, nil
}

func (o *CheckDomainResponse) UnmarshalJSON(data []byte) (err error) {
	varCheckDomainResponse := _CheckDomainResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCheckDomainResponse)

	if err != nil {
		return err
	}

	*o = CheckDomainResponse(varCheckDomainResponse)

	return err
}
