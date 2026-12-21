// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateZoneCommand Command to update a DNS zone.
type UpdateZoneCommand struct {
	// Name of the template to use
	Template *string `json:"template,omitempty"`
	// Unless false, the zone is linked to the template
	Link *bool `json:"link,omitempty"`
	// IP address of the (hidden) master. To convert a slave zone to a master zone, send an update command with empty value for master
	Master *string `json:"master,omitempty"`
	// List of name servers for the DNS zone
	NS []string `json:"ns,omitempty"`
	// Provision zone with DNSSEC
	DNSSEC *bool `json:"dnssec,omitempty"`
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
	// The DNS records of the zone
	Records []DNSRecordCommand `json:"records,omitempty"`
}

// NewUpdateZoneCommand returns a UpdateZoneCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateZoneCommand() *UpdateZoneCommand {
	this := UpdateZoneCommand{}
	return &this
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// SetTemplate sets the Template field.
func (o *UpdateZoneCommand) SetTemplate(v string) {
	o.Template = &v
}

// GetLink returns the Link field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetLink() bool {
	if o == nil || isNil(o.Link) {
		var ret bool
		return ret
	}
	return *o.Link
}

// SetLink sets the Link field.
func (o *UpdateZoneCommand) SetLink(v bool) {
	o.Link = &v
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

// SetMaster sets the Master field.
func (o *UpdateZoneCommand) SetMaster(v string) {
	o.Master = &v
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// SetNS sets the NS field.
func (o *UpdateZoneCommand) SetNS(v []string) {
	o.NS = v
}

// GetDNSSEC returns the DNSSEC field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetDNSSEC() bool {
	if o == nil || isNil(o.DNSSEC) {
		var ret bool
		return ret
	}
	return *o.DNSSEC
}

// SetDNSSEC sets the DNSSEC field.
func (o *UpdateZoneCommand) SetDNSSEC(v bool) {
	o.DNSSEC = &v
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// SetHostMaster sets the HostMaster field.
func (o *UpdateZoneCommand) SetHostMaster(v string) {
	o.HostMaster = &v
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// SetRefresh sets the Refresh field.
func (o *UpdateZoneCommand) SetRefresh(v int32) {
	o.Refresh = &v
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// SetRetry sets the Retry field.
func (o *UpdateZoneCommand) SetRetry(v int32) {
	o.Retry = &v
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// SetExpire sets the Expire field.
func (o *UpdateZoneCommand) SetExpire(v int32) {
	o.Expire = &v
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// SetTTL sets the TTL field.
func (o *UpdateZoneCommand) SetTTL(v int32) {
	o.TTL = &v
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *UpdateZoneCommand) GetRecords() []DNSRecordCommand {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecordCommand
		return ret
	}
	return o.Records
}

// SetRecords sets the Records field.
func (o *UpdateZoneCommand) SetRecords(v []DNSRecordCommand) {
	o.Records = v
}

func (o UpdateZoneCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateZoneCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Template) {
		toSerialize["template"] = o.Template
	}
	if !isNil(o.Link) {
		toSerialize["link"] = o.Link
	}
	if !isNil(o.Master) {
		toSerialize["master"] = o.Master
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.DNSSEC) {
		toSerialize["dnssec"] = o.DNSSEC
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
	if !isNil(o.Records) {
		toSerialize["records"] = o.Records
	}
	return toSerialize, nil
}
