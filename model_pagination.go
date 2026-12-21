// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// Pagination Pagination metadata
type Pagination struct {
	// The total number of matched entities. Returned by default, absent when the request sets total=false
	Total *int64 `json:"total,omitempty"`
	// The offset applied. Absent on an export (export=true)
	Offset *int32 `json:"offset,omitempty"`
	// The maximum number of entities returned. Absent on an export (export=true)
	Limit *int32 `json:"limit,omitempty"`
}

// NewPagination returns a Pagination with the properties the api requires, and no
// other: a property left unset is not sent.
func NewPagination() *Pagination {
	this := Pagination{}
	return &this
}

// GetTotal returns the Total field value if set, zero value otherwise.
func (o *Pagination) GetTotal() int64 {
	if o == nil || isNil(o.Total) {
		var ret int64
		return ret
	}
	return *o.Total
}

// GetOffset returns the Offset field value if set, zero value otherwise.
func (o *Pagination) GetOffset() int32 {
	if o == nil || isNil(o.Offset) {
		var ret int32
		return ret
	}
	return *o.Offset
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *Pagination) GetLimit() int32 {
	if o == nil || isNil(o.Limit) {
		var ret int32
		return ret
	}
	return *o.Limit
}

func (o Pagination) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Pagination) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Total) {
		toSerialize["total"] = o.Total
	}
	if !isNil(o.Offset) {
		toSerialize["offset"] = o.Offset
	}
	if !isNil(o.Limit) {
		toSerialize["limit"] = o.Limit
	}
	return toSerialize, nil
}
