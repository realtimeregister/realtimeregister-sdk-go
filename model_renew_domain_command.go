// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// RenewDomainCommand Command to renew a domain.
type RenewDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The period the domain has to be renewed for in months, if not specified the minimum renew length for the TLD will be used
	Period *int32 `json:"period,omitempty"`
	// The expiry date of the domain before the processing of the renew command. This optional field serves to prevent duplicate renews when reattempting a renew.
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
}

// NewRenewDomainCommand returns a RenewDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewRenewDomainCommand() *RenewDomainCommand {
	this := RenewDomainCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *RenewDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *RenewDomainCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *RenewDomainCommand) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// SetPeriod sets the Period field.
func (o *RenewDomainCommand) SetPeriod(v int32) {
	o.Period = &v
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *RenewDomainCommand) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// SetExpiryDate sets the ExpiryDate field.
func (o *RenewDomainCommand) SetExpiryDate(v time.Time) {
	o.ExpiryDate = &v
}

func (o RenewDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o RenewDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	return toSerialize, nil
}
