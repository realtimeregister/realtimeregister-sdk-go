// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// DNSZoneQueryCount is a model of the api.
type DNSZoneQueryCount struct {
	Date    *string  `json:"date,omitempty"`
	Qcount  *float32 `json:"qcount,omitempty"`
	Nxcount *float32 `json:"nxcount,omitempty"`
}

// NewDNSZoneQueryCount returns a DNSZoneQueryCount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSZoneQueryCount() *DNSZoneQueryCount {
	this := DNSZoneQueryCount{}
	return &this
}

// GetDate returns the Date field value if set, zero value otherwise.
func (o *DNSZoneQueryCount) GetDate() string {
	if o == nil || isNil(o.Date) {
		var ret string
		return ret
	}
	return *o.Date
}

// GetQcount returns the Qcount field value if set, zero value otherwise.
func (o *DNSZoneQueryCount) GetQcount() float32 {
	if o == nil || isNil(o.Qcount) {
		var ret float32
		return ret
	}
	return *o.Qcount
}

// GetNxcount returns the Nxcount field value if set, zero value otherwise.
func (o *DNSZoneQueryCount) GetNxcount() float32 {
	if o == nil || isNil(o.Nxcount) {
		var ret float32
		return ret
	}
	return *o.Nxcount
}

func (o DNSZoneQueryCount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSZoneQueryCount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Date) {
		toSerialize["date"] = o.Date
	}
	if !isNil(o.Qcount) {
		toSerialize["qcount"] = o.Qcount
	}
	if !isNil(o.Nxcount) {
		toSerialize["nxcount"] = o.Nxcount
	}
	return toSerialize, nil
}
