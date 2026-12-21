// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DNSRecord A DNS record
type DNSRecord struct {
	// The full record name.
	Name string `json:"name"`
	// Type specific content of the record
	Content string `json:"content"`
	// The record type
	Type DNSRecordType `json:"type"`
	// The duration that the record may be cached, in seconds
	TTL int32 `json:"ttl"`
	// The priority, mandatory if "type" is MX or SRV
	Prio *int32 `json:"prio,omitempty"`
}

type _DnsRecord DNSRecord

// NewDNSRecord returns a DNSRecord with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDNSRecord(name string, content string, type_ DNSRecordType, ttl int32) *DNSRecord {
	this := DNSRecord{}
	this.Name = name
	this.Content = content
	this.Type = type_
	this.TTL = ttl
	return &this
}

// GetName returns the Name field value
func (o *DNSRecord) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetContent returns the Content field value
func (o *DNSRecord) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Content
}

// GetType returns the Type field value
func (o *DNSRecord) GetType() DNSRecordType {
	if o == nil {
		var ret DNSRecordType
		return ret
	}

	return o.Type
}

// GetTTL returns the TTL field value
func (o *DNSRecord) GetTTL() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.TTL
}

// GetPrio returns the Prio field value if set, zero value otherwise.
func (o *DNSRecord) GetPrio() int32 {
	if o == nil || isNil(o.Prio) {
		var ret int32
		return ret
	}
	return *o.Prio
}

func (o DNSRecord) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DNSRecord) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["content"] = o.Content
	toSerialize["type"] = o.Type
	toSerialize["ttl"] = o.TTL
	if !isNil(o.Prio) {
		toSerialize["prio"] = o.Prio
	}
	return toSerialize, nil
}

func (o *DNSRecord) UnmarshalJSON(data []byte) (err error) {
	varDnsRecord := _DnsRecord{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDnsRecord)

	if err != nil {
		return err
	}

	*o = DNSRecord(varDnsRecord)

	return err
}
