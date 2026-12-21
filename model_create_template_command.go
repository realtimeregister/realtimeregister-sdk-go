// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// CreateTemplateCommand Command to create a DNS template.
type CreateTemplateCommand struct {
	// The email address of the hostmaster
	// The api's default is "hostmaster@##DOMAIN##": the client does not send it for you.
	HostMaster *string `json:"hostMaster,omitempty"`
	// The time when the slave will try to refresh the zone from the master, in seconds
	// The api's default is 3600: the client does not send it for you.
	Refresh *int32 `json:"refresh,omitempty"`
	// The time between retries if the slave (secondary) fails to contact the master when refresh has expired, in seconds
	// The api's default is 3600: the client does not send it for you.
	Retry *int32 `json:"retry,omitempty"`
	// Indicates when the zone data is no longer authoritative, in seconds
	// The api's default is 1209600: the client does not send it for you.
	Expire *int32 `json:"expire,omitempty"`
	// The duration that the record may be cached, in seconds
	// The api's default is 3600: the client does not send it for you.
	TTL *int32 `json:"ttl,omitempty"`
	// DNS records
	Records []DNSRecordCommand `json:"records,omitempty"`
}

// NewCreateTemplateCommand returns a CreateTemplateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateTemplateCommand() *CreateTemplateCommand {
	this := CreateTemplateCommand{}
	return &this
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// SetHostMaster sets the HostMaster field.
func (o *CreateTemplateCommand) SetHostMaster(v string) {
	o.HostMaster = &v
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// SetRefresh sets the Refresh field.
func (o *CreateTemplateCommand) SetRefresh(v int32) {
	o.Refresh = &v
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// SetRetry sets the Retry field.
func (o *CreateTemplateCommand) SetRetry(v int32) {
	o.Retry = &v
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// SetExpire sets the Expire field.
func (o *CreateTemplateCommand) SetExpire(v int32) {
	o.Expire = &v
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// SetTTL sets the TTL field.
func (o *CreateTemplateCommand) SetTTL(v int32) {
	o.TTL = &v
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *CreateTemplateCommand) GetRecords() []DNSRecordCommand {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecordCommand
		return ret
	}
	return o.Records
}

// SetRecords sets the Records field.
func (o *CreateTemplateCommand) SetRecords(v []DNSRecordCommand) {
	o.Records = v
}

func (o CreateTemplateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateTemplateCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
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
