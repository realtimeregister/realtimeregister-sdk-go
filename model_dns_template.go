// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DNSTemplate A DNS template
type DNSTemplate struct {
	// The date the template was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the template was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// Name of the template
	Name string `json:"name"`
	// The customer handle
	Customer string `json:"customer"`
	// The email address of the hostmaster
	HostMaster string `json:"hostMaster"`
	// The time when the slave will try to refresh the zone from the master, in seconds
	Refresh int32 `json:"refresh"`
	// The time between retries if the slave (secondary) fails to contact the master when refresh has expired, in seconds
	Retry int32 `json:"retry"`
	// Indicates when the zone data is no longer authoritative, in seconds
	Expire int32 `json:"expire"`
	// The duration that the record may be cached, in seconds
	TTL int32 `json:"ttl"`
	// Default DNS records
	DefaultRecords []DNSRecord `json:"defaultRecords"`
	// DNS records
	Records []DNSRecord `json:"records,omitempty"`
}

type _DnsTemplate DNSTemplate

// NewDNSTemplate returns a DNSTemplate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSTemplate(createdDate time.Time, name string, customer string, hostMaster string, refresh int32, retry int32, expire int32, ttl int32, defaultRecords []DNSRecord) *DNSTemplate {
	this := DNSTemplate{}
	this.CreatedDate = createdDate
	this.Name = name
	this.Customer = customer
	this.HostMaster = hostMaster
	this.Refresh = refresh
	this.Retry = retry
	this.Expire = expire
	this.TTL = ttl
	this.DefaultRecords = defaultRecords
	return &this
}

// GetCreatedDate returns the CreatedDate field value
func (o *DNSTemplate) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *DNSTemplate) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetName returns the Name field value
func (o *DNSTemplate) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetCustomer returns the Customer field value
func (o *DNSTemplate) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetHostMaster returns the HostMaster field value
func (o *DNSTemplate) GetHostMaster() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HostMaster
}

// GetRefresh returns the Refresh field value
func (o *DNSTemplate) GetRefresh() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Refresh
}

// GetRetry returns the Retry field value
func (o *DNSTemplate) GetRetry() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Retry
}

// GetExpire returns the Expire field value
func (o *DNSTemplate) GetExpire() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Expire
}

// GetTTL returns the TTL field value
func (o *DNSTemplate) GetTTL() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.TTL
}

// GetDefaultRecords returns the DefaultRecords field value
func (o *DNSTemplate) GetDefaultRecords() []DNSRecord {
	if o == nil {
		var ret []DNSRecord
		return ret
	}

	return o.DefaultRecords
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *DNSTemplate) GetRecords() []DNSRecord {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecord
		return ret
	}
	return o.Records
}

func (o DNSTemplate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSTemplate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["name"] = o.Name
	toSerialize["customer"] = o.Customer
	toSerialize["hostMaster"] = o.HostMaster
	toSerialize["refresh"] = o.Refresh
	toSerialize["retry"] = o.Retry
	toSerialize["expire"] = o.Expire
	toSerialize["ttl"] = o.TTL
	toSerialize["defaultRecords"] = o.DefaultRecords
	if !isNil(o.Records) {
		toSerialize["records"] = o.Records
	}
	return toSerialize, nil
}

func (o *DNSTemplate) UnmarshalJSON(data []byte) (err error) {
	varDnsTemplate := _DnsTemplate{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDnsTemplate)

	if err != nil {
		return err
	}

	*o = DNSTemplate(varDnsTemplate)

	return err
}
