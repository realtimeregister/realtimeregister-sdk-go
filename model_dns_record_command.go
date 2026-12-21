// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DNSRecordCommand A DNS record
type DNSRecordCommand struct {
	// The record type
	Type DNSRecordType `json:"type"`
	// Type specific content of the record
	Content string `json:"content"`
	// The record name. ##DOMAIN## will be replaced by the domain name to which this template will be applied
	Name string `json:"name"`
	// The duration that the record may be cached, in seconds (if not set, the default ttl of the template is used)
	TTL *int32 `json:"ttl,omitempty"`
	// The priority, mandatory if "type" is MX or SRV
	Prio *int32 `json:"prio,omitempty"`
}

type _DnsRecordCommand DNSRecordCommand

// NewDNSRecordCommand returns a DNSRecordCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSRecordCommand(type_ DNSRecordType, content string, name string) *DNSRecordCommand {
	this := DNSRecordCommand{}
	this.Type = type_
	this.Content = content
	this.Name = name
	return &this
}

// GetType returns the Type field value
func (o *DNSRecordCommand) GetType() DNSRecordType {
	if o == nil {
		var ret DNSRecordType
		return ret
	}

	return o.Type
}

// SetType sets field value
func (o *DNSRecordCommand) SetType(v DNSRecordType) {
	o.Type = v
}

// GetContent returns the Content field value
func (o *DNSRecordCommand) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Content
}

// SetContent sets field value
func (o *DNSRecordCommand) SetContent(v string) {
	o.Content = v
}

// GetName returns the Name field value
func (o *DNSRecordCommand) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// SetName sets field value
func (o *DNSRecordCommand) SetName(v string) {
	o.Name = v
}

// GetTTL returns the TTL field value if set, zero value otherwise.
func (o *DNSRecordCommand) GetTTL() int32 {
	if o == nil || isNil(o.TTL) {
		var ret int32
		return ret
	}
	return *o.TTL
}

// SetTTL sets the TTL field.
func (o *DNSRecordCommand) SetTTL(v int32) {
	o.TTL = &v
}

// GetPrio returns the Prio field value if set, zero value otherwise.
func (o *DNSRecordCommand) GetPrio() int32 {
	if o == nil || isNil(o.Prio) {
		var ret int32
		return ret
	}
	return *o.Prio
}

// SetPrio sets the Prio field.
func (o *DNSRecordCommand) SetPrio(v int32) {
	o.Prio = &v
}

func (o DNSRecordCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSRecordCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["type"] = o.Type
	toSerialize["content"] = o.Content
	toSerialize["name"] = o.Name
	if !isNil(o.TTL) {
		toSerialize["ttl"] = o.TTL
	}
	if !isNil(o.Prio) {
		toSerialize["prio"] = o.Prio
	}
	return toSerialize, nil
}

func (o *DNSRecordCommand) UnmarshalJSON(data []byte) (err error) {
	varDnsRecordCommand := _DnsRecordCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDnsRecordCommand)

	if err != nil {
		return err
	}

	*o = DNSRecordCommand(varDnsRecordCommand)

	return err
}
