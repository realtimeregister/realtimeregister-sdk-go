// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseDNSTemplate A DNS template
//
// The shape a `fields` selection answers with: DNSTemplate with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DNSTemplate and its guarantees back.
type SparseDNSTemplate struct {
	// The date the template was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the template was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// Name of the template
	Name *string `json:"name,omitempty"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The email address of the hostmaster
	HostMaster *string `json:"hostMaster,omitempty"`
	// The time when the slave will try to refresh the zone from the master, in seconds
	Refresh *int32 `json:"refresh,omitempty"`
	// The time between retries if the slave (secondary) fails to contact the master when refresh has expired, in seconds
	Retry *int32 `json:"retry,omitempty"`
	// Indicates when the zone data is no longer authoritative, in seconds
	Expire *int32 `json:"expire,omitempty"`
	// The duration that the record may be cached, in seconds
	TTL *int32 `json:"ttl,omitempty"`
	// Default DNS records
	DefaultRecords []DNSRecord `json:"defaultRecords,omitempty"`
	// DNS records
	Records []DNSRecord `json:"records,omitempty"`
}

// NewSparseDNSTemplate returns a SparseDNSTemplate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDNSTemplate() *SparseDNSTemplate {
	this := SparseDNSTemplate{}
	return &this
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// GetDefaultRecords returns the DefaultRecords field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetDefaultRecords() []DNSRecord {
	if o == nil || isNil(o.DefaultRecords) {
		var ret []DNSRecord
		return ret
	}
	return o.DefaultRecords
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *SparseDNSTemplate) GetRecords() []DNSRecord {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecord
		return ret
	}
	return o.Records
}

func (o SparseDNSTemplate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDNSTemplate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.HostMaster) {
		toSerialize["hostMaster"] = o.HostMaster
	}
	if !isNil(o.Refresh) {
		toSerialize["refresh"] = o.Refresh
	}
	if !isNil(o.Retry) {
		toSerialize["retry"] = o.Retry
	}
	if !isNil(o.Expire) {
		toSerialize["expire"] = o.Expire
	}
	if !isNil(o.TTL) {
		toSerialize["ttl"] = o.TTL
	}
	if !isNil(o.DefaultRecords) {
		toSerialize["defaultRecords"] = o.DefaultRecords
	}
	if !isNil(o.Records) {
		toSerialize["records"] = o.Records
	}
	return toSerialize, nil
}
