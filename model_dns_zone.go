// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DNSZone A DNS zone
type DNSZone struct {
	// The DNS zone ID
	ID int64 `json:"id"`
	// The date the zone was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the zone was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The date the (previously managed) zone will be removed
	DeletionDate *time.Time `json:"deletionDate,omitempty"`
	// The customer handle
	Customer string `json:"customer"`
	// Name of the DNS zone
	Name string `json:"name"`
	// The DNS service of the zone
	Service DNSService `json:"service"`
	// Name of the template the zone is linked to
	Template *string `json:"template,omitempty"`
	// IP address of the (hidden) master
	Master *string `json:"master,omitempty"`
	// List of name servers for the DNS zone
	NS []string `json:"ns,omitempty"`
	// DNSSEC key data for the zone
	KeyData []KeyData `json:"keyData,omitempty"`
	// Whether or not the zone is signed with DNSSEC
	DNSSEC bool `json:"dnssec"`
	// Whether or not the zone is managed through the domain
	Managed bool `json:"managed"`
	// The email address of the hostmaster, absent on a zone with a master when records have not yet been synced
	HostMaster *string `json:"hostMaster,omitempty"`
	// The time when the slave will try to refresh the zone from the master, in seconds, absent on a zone with a master when records have not yet been synced
	Refresh *int32 `json:"refresh,omitempty"`
	// The time between retries if the slave (secondary) fails to contact the master when refresh has expired, in seconds, absent on a zone with a master when records have not yet been synced
	Retry *int32 `json:"retry,omitempty"`
	// Indicates when the zone data is no longer authoritative, in seconds, absent on a zone with a master when records have not yet been synced
	Expire *int32 `json:"expire,omitempty"`
	// The duration that the record may be cached, in seconds, absent on a zone with a master when records have not yet been synced
	TTL *int32 `json:"ttl,omitempty"`
	// The default DNS records of the zone, absent on a zone with a master when records have not yet been synced
	DefaultRecords []DNSRecord `json:"defaultRecords,omitempty"`
	// The DNS records of the zone
	Records []DNSRecord `json:"records,omitempty"`
}

type _DnsZone DNSZone

// NewDNSZone returns a DNSZone with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSZone(iD int64, createdDate time.Time, customer string, name string, service DNSService, dnssec bool, managed bool) *DNSZone {
	this := DNSZone{}
	this.ID = iD
	this.CreatedDate = createdDate
	this.Customer = customer
	this.Name = name
	this.Service = service
	this.DNSSEC = dnssec
	this.Managed = managed
	return &this
}

// GetID returns the ID field value
func (o *DNSZone) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetCreatedDate returns the CreatedDate field value
func (o *DNSZone) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *DNSZone) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetDeletionDate returns the DeletionDate field value if set, zero value otherwise.
func (o *DNSZone) GetDeletionDate() time.Time {
	if o == nil || isNil(o.DeletionDate) {
		var ret time.Time
		return ret
	}
	return *o.DeletionDate
}

// GetCustomer returns the Customer field value
func (o *DNSZone) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetName returns the Name field value
func (o *DNSZone) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetService returns the Service field value
func (o *DNSZone) GetService() DNSService {
	if o == nil {
		var ret DNSService
		return ret
	}

	return o.Service
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *DNSZone) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *DNSZone) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *DNSZone) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *DNSZone) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// GetDNSSEC returns the DNSSEC field value
func (o *DNSZone) GetDNSSEC() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.DNSSEC
}

// GetManaged returns the Managed field value
func (o *DNSZone) GetManaged() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Managed
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *DNSZone) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *DNSZone) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *DNSZone) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *DNSZone) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *DNSZone) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// GetDefaultRecords returns the DefaultRecords field value if set, zero value otherwise.
func (o *DNSZone) GetDefaultRecords() []DNSRecord {
	if o == nil || isNil(o.DefaultRecords) {
		var ret []DNSRecord
		return ret
	}
	return o.DefaultRecords
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *DNSZone) GetRecords() []DNSRecord {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecord
		return ret
	}
	return o.Records
}

func (o DNSZone) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSZone) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.DeletionDate) {
		toSerialize["deletionDate"] = o.DeletionDate
	}
	toSerialize["customer"] = o.Customer
	toSerialize["name"] = o.Name
	toSerialize["service"] = o.Service
	if !isNil(o.Template) {
		toSerialize["template"] = o.Template
	}
	if !isNil(o.Master) {
		toSerialize["master"] = o.Master
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	toSerialize["dnssec"] = o.DNSSEC
	toSerialize["managed"] = o.Managed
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

func (o *DNSZone) UnmarshalJSON(data []byte) (err error) {
	varDnsZone := _DnsZone{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDnsZone)

	if err != nil {
		return err
	}

	*o = DNSZone(varDnsZone)

	return err
}
