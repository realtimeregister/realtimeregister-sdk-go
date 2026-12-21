// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ProviderDowntime A scheduled provider downtime window
type ProviderDowntime struct {
	// The downtime ID
	ID int64 `json:"id"`
	// The provider the downtime applies to
	Provider Provider `json:"provider"`
	// The start date of the downtime
	StartDate time.Time `json:"startDate"`
	// The end date of the downtime
	EndDate time.Time `json:"endDate"`
	// Reason of downtime
	Reason *string `json:"reason,omitempty"`
}

type _ProviderDowntime ProviderDowntime

// NewProviderDowntime returns a ProviderDowntime with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProviderDowntime(iD int64, provider Provider, startDate time.Time, endDate time.Time) *ProviderDowntime {
	this := ProviderDowntime{}
	this.ID = iD
	this.Provider = provider
	this.StartDate = startDate
	this.EndDate = endDate
	return &this
}

// GetID returns the ID field value
func (o *ProviderDowntime) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetProvider returns the Provider field value
func (o *ProviderDowntime) GetProvider() Provider {
	if o == nil {
		var ret Provider
		return ret
	}

	return o.Provider
}

// GetStartDate returns the StartDate field value
func (o *ProviderDowntime) GetStartDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.StartDate
}

// GetEndDate returns the EndDate field value
func (o *ProviderDowntime) GetEndDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.EndDate
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *ProviderDowntime) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

func (o ProviderDowntime) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProviderDowntime) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["provider"] = o.Provider
	toSerialize["startDate"] = o.StartDate
	toSerialize["endDate"] = o.EndDate
	if !isNil(o.Reason) {
		toSerialize["reason"] = o.Reason
	}
	return toSerialize, nil
}

func (o *ProviderDowntime) UnmarshalJSON(data []byte) (err error) {
	varProviderDowntime := _ProviderDowntime{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProviderDowntime)

	if err != nil {
		return err
	}

	*o = ProviderDowntime(varProviderDowntime)

	return err
}
