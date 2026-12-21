// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateTemplateCommand Command to update a template.
type UpdateTemplateCommand struct {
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
	// DNS records
	Records []DNSRecordCommand `json:"records,omitempty"`
}

// NewUpdateTemplateCommand returns a UpdateTemplateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateTemplateCommand() *UpdateTemplateCommand {
	this := UpdateTemplateCommand{}
	return &this
}

// GetHostMaster returns the HostMaster field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetHostMaster() string {
	if o == nil || isNil(o.HostMaster) {
		var ret string
		return ret
	}
	return *o.HostMaster
}

// SetHostMaster sets the HostMaster field.
func (o *UpdateTemplateCommand) SetHostMaster(v string) {
	o.HostMaster = &v
}

// GetRefresh returns the Refresh field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetRefresh() int32 {
	if o == nil || isNil(o.Refresh) {
		var ret int32
		return ret
	}
	return *o.Refresh
}

// SetRefresh sets the Refresh field.
func (o *UpdateTemplateCommand) SetRefresh(v int32) {
	o.Refresh = &v
}

// GetRetry returns the Retry field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetRetry() int32 {
	if o == nil || isNil(o.Retry) {
		var ret int32
		return ret
	}
	return *o.Retry
}

// SetRetry sets the Retry field.
func (o *UpdateTemplateCommand) SetRetry(v int32) {
	o.Retry = &v
}

// GetExpire returns the Expire field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetExpire() int32 {
	if o == nil || isNil(o.Expire) {
		var ret int32
		return ret
	}
	return *o.Expire
}

// SetExpire sets the Expire field.
func (o *UpdateTemplateCommand) SetExpire(v int32) {
	o.Expire = &v
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// SetTTL sets the TTL field.
func (o *UpdateTemplateCommand) SetTTL(v int32) {
	o.TTL = &v
}

// GetRecords returns the Records field value if set, zero value otherwise.
func (o *UpdateTemplateCommand) GetRecords() []DNSRecordCommand {
	if o == nil || isNil(o.Records) {
		var ret []DNSRecordCommand
		return ret
	}
	return o.Records
}

// SetRecords sets the Records field.
func (o *UpdateTemplateCommand) SetRecords(v []DNSRecordCommand) {
	o.Records = v
}

func (o UpdateTemplateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateTemplateCommand) toMap() (map[string]interface{}, error) {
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
