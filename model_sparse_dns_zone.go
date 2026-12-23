// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseDNSZone A DNS zone
//
// The shape a `fields` selection answers with: DNSZone with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full DNSZone and its guarantees back.
type SparseDNSZone struct {
	// The DNS zone ID
	ID *int64 `json:"id,omitempty"`
	// The date the zone was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the zone was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The date the (previously managed) zone will be removed
	DeletionDate *time.Time `json:"deletionDate,omitempty"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// Name of the DNS zone
	Name *string `json:"name,omitempty"`
	// The DNS service of the zone
	Service *DNSService `json:"service,omitempty"`
	// Name of the template the zone is linked to
	Template *string `json:"template,omitempty"`
	// IP address of the (hidden) master
	Master *string `json:"master,omitempty"`
	// List of name servers for the DNS zone
	NS []string `json:"ns,omitempty"`
	// DNSSEC key data for the zone
	KeyData []KeyData `json:"keyData,omitempty"`
	// Whether or not the zone is signed with DNSSEC
	DNSSEC *bool `json:"dnssec,omitempty"`
	// Whether or not the zone is managed through the domain
	Managed *bool `json:"managed,omitempty"`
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

// NewSparseDNSZone returns a SparseDNSZone with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDNSZone() *SparseDNSZone {
	this := SparseDNSZone{}
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseDNSZone) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseDNSZone) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseDNSZone) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetDeletionDate returns the DeletionDate field value if set, zero value otherwise.
func (o *SparseDNSZone) GetDeletionDate() time.Time {
	if o == nil || isNil(o.DeletionDate) {
		var ret time.Time
		return ret
	}
	return *o.DeletionDate
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseDNSZone) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseDNSZone) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *SparseDNSZone) GetService() DNSService {
	if o == nil || isNil(o.Service) {
		var ret DNSService
		return ret
	}
	return *o.Service
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *SparseDNSZone) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *SparseDNSZone) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *SparseDNSZone) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *SparseDNSZone) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// GetDNSSEC returns the DNSSEC field value if set, zero value otherwise.
func (o *SparseDNSZone) GetDNSSEC() bool {
	if o == nil || isNil(o.DNSSEC) {
		var ret bool
		return ret
	}
	return *o.DNSSEC
}

// GetManaged returns the Managed field value if set, zero value otherwise.
func (o *SparseDNSZone) GetManaged() bool {
	if o == nil || isNil(o.Managed) {
		var ret bool
		return ret
	}
	return *o.Managed
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *SparseDNSZone) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *SparseDNSZone) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *SparseDNSZone) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *SparseDNSZone) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *SparseDNSZone) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// GetDefaultRecords returns the DefaultRecords field value if set, zero value otherwise.
func (o *SparseDNSZone) GetDefaultRecords() []DNSRecord {
	if o == nil || isNil(o.DefaultRecords) {
		var ret []DNSRecord
		return ret
	}
	return o.DefaultRecords
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *SparseDNSZone) GetRecords() []DNSRecord {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecord
		return ret
	}
	return o.Records
}

func (o SparseDNSZone) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDNSZone) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.DeletionDate) {
		toSerialize["deletionDate"] = o.DeletionDate
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Service) {
		toSerialize["service"] = o.Service
	}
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
	if !isNil(o.DNSSEC) {
		toSerialize["dnssec"] = o.DNSSEC
	}
	if !isNil(o.Managed) {
		toSerialize["managed"] = o.Managed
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
