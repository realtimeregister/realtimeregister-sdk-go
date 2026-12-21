// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// DNSZoneStats DNS zone statistics
type DNSZoneStats struct {
	// Queries statistics
	Queries []DNSZoneQueryCount `json:"queries,omitempty"`
}

// NewDNSZoneStats returns a DNSZoneStats with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSZoneStats() *DNSZoneStats {
	this := DNSZoneStats{}
	return &this
}

// GetQueries returns the Queries field value if set, zero value otherwise.
func (o *DNSZoneStats) GetQueries() []DNSZoneQueryCount {
	if o == nil || isNil(o.Queries) {
		var ret []DNSZoneQueryCount
		return ret
	}
	return o.Queries
}

func (o DNSZoneStats) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSZoneStats) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Queries) {
		toSerialize["queries"] = o.Queries
	}
	return toSerialize, nil
}
