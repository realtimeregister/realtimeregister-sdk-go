// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DomainZone DNS zone associated with the domain
type DomainZone struct {
	// ID of the DNS zone
	ID int64 `json:"id"`
	// Service associated with the DNS zone
	Service DNSService `json:"service"`
	// DNSSEC status of the DNS zone
	DNSSEC bool `json:"dnssec"`
	// Name of the template
	Template *string `json:"template,omitempty"`
	// IP address of the (hidden) master
	Master *string `json:"master,omitempty"`
}

type _DomainZone DomainZone

// NewDomainZone returns a DomainZone with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainZone(iD int64, service DNSService, dnssec bool) *DomainZone {
	this := DomainZone{}
	this.ID = iD
	this.Service = service
	this.DNSSEC = dnssec
	return &this
}

// GetID returns the ID field value
func (o *DomainZone) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetService returns the Service field value
func (o *DomainZone) GetService() DNSService {
	if o == nil {
		var ret DNSService
		return ret
	}

	return o.Service
}

// GetDNSSEC returns the DNSSEC field value
func (o *DomainZone) GetDNSSEC() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.DNSSEC
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *DomainZone) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *DomainZone) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

func (o DomainZone) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainZone) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["service"] = o.Service
	toSerialize["dnssec"] = o.DNSSEC
	if !isNil(o.Template) {
		toSerialize["template"] = o.Template
	}
	if !isNil(o.Master) {
		toSerialize["master"] = o.Master
	}
	return toSerialize, nil
}

func (o *DomainZone) UnmarshalJSON(data []byte) (err error) {
	varDomainZone := _DomainZone{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainZone)

	if err != nil {
		return err
	}

	*o = DomainZone(varDomainZone)

	return err
}
