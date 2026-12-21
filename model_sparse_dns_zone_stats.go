// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseDNSZoneStats DNS zone statistics
//
// The shape a `fields` selection answers with: DNSZoneStats with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DNSZoneStats and its guarantees back.
type SparseDNSZoneStats struct {
	// Queries statistics
	Queries []DNSZoneQueryCount `json:"queries,omitempty"`
}

// NewSparseDNSZoneStats returns a SparseDNSZoneStats with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDNSZoneStats() *SparseDNSZoneStats {
	this := SparseDNSZoneStats{}
	return &this
}

// GetQueries returns the Queries field value if set, zero value otherwise.
func (o *SparseDNSZoneStats) GetQueries() []DNSZoneQueryCount {
	if o == nil || isNil(o.Queries) {
		var ret []DNSZoneQueryCount
		return ret
	}
	return o.Queries
}

func (o SparseDNSZoneStats) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDNSZoneStats) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Queries) {
		toSerialize["queries"] = o.Queries
	}
	return toSerialize, nil
}
