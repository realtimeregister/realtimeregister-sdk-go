// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseProviderDowntime A scheduled provider downtime window
//
// The shape a `fields` selection answers with: ProviderDowntime with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ProviderDowntime and its guarantees back.
type SparseProviderDowntime struct {
	// The downtime ID
	ID *int64 `json:"id,omitempty"`
	// The provider the downtime applies to
	Provider *Provider `json:"provider,omitempty"`
	// The start date of the downtime
	StartDate *time.Time `json:"startDate,omitempty"`
	// The end date of the downtime
	EndDate *time.Time `json:"endDate,omitempty"`
	// Reason of downtime
	Reason *string `json:"reason,omitempty"`
}

// NewSparseProviderDowntime returns a SparseProviderDowntime with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseProviderDowntime() *SparseProviderDowntime {
	this := SparseProviderDowntime{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseProviderDowntime) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *SparseProviderDowntime) GetProvider() Provider {
	if o == nil || isNil(o.Provider) {
		var ret Provider
		return ret
	}
	return *o.Provider
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *SparseProviderDowntime) GetStartDate() time.Time {
	if o == nil || isNil(o.StartDate) {
		var ret time.Time
		return ret
	}
	return *o.StartDate
}

// GetEndDate returns the EndDate field value if set, zero value otherwise.
func (o *SparseProviderDowntime) GetEndDate() time.Time {
	if o == nil || isNil(o.EndDate) {
		var ret time.Time
		return ret
	}
	return *o.EndDate
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *SparseProviderDowntime) GetReason() string {
	if o == nil || isNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

func (o SparseProviderDowntime) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseProviderDowntime) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	if !isNil(o.StartDate) {
		toSerialize["startDate"] = o.StartDate
	}
	if !isNil(o.EndDate) {
		toSerialize["endDate"] = o.EndDate
	}
	if !isNil(o.Reason) {
		toSerialize["reason"] = o.Reason
	}
	return toSerialize, nil
}
