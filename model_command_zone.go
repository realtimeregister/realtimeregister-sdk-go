// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// CommandZone DNS zone configuration supplied with a domain command.
type CommandZone struct {
	// DNS service to provision, defaults to BASIC
	Service *DNSService `json:"service,omitempty"`
	// In case of a new zone, the template to use
	Template *string `json:"template,omitempty"`
	// Unless false, the zone is linked to the template
	Link *bool `json:"link,omitempty"`
	// In case of a new zone, the IP address of the (hidden) master
	Master *string `json:"master,omitempty"`
	// In case of a new zone, provision zone with DNSSEC
	DNSSEC *bool `json:"dnssec,omitempty"`
}

// NewCommandZone returns a CommandZone with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCommandZone() *CommandZone {
	this := CommandZone{}
	return &this
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *CommandZone) GetService() DNSService {
	if o == nil || isNil(o.Service) {
		var ret DNSService
		return ret
	}
	return *o.Service
}

// SetService sets the Service field.
func (o *CommandZone) SetService(v DNSService) {
	o.Service = &v
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *CommandZone) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// SetTemplate sets the Template field.
func (o *CommandZone) SetTemplate(v string) {
	o.Template = &v
}

// GetLink returns the Link field value if set, zero value otherwise.
func (o *CommandZone) GetLink() bool {
	if o == nil || isNil(o.Link) {
		var ret bool
		return ret
	}
	return *o.Link
}

// SetLink sets the Link field.
func (o *CommandZone) SetLink(v bool) {
	o.Link = &v
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *CommandZone) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

// SetMaster sets the Master field.
func (o *CommandZone) SetMaster(v string) {
	o.Master = &v
}

// GetDNSSEC returns the DNSSEC field value if set, zero value otherwise.
func (o *CommandZone) GetDNSSEC() bool {
	if o == nil || isNil(o.DNSSEC) {
		var ret bool
		return ret
	}
	return *o.DNSSEC
}

// SetDNSSEC sets the DNSSEC field.
func (o *CommandZone) SetDNSSEC(v bool) {
	o.DNSSEC = &v
}

func (o CommandZone) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CommandZone) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Service) {
		toSerialize["service"] = o.Service
	}
	if !isNil(o.Template) {
		toSerialize["template"] = o.Template
	}
	if !isNil(o.Link) {
		toSerialize["link"] = o.Link
	}
	if !isNil(o.Master) {
		toSerialize["master"] = o.Master
	}
	if !isNil(o.DNSSEC) {
		toSerialize["dnssec"] = o.DNSSEC
	}
	return toSerialize, nil
}
