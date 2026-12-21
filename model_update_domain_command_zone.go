// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateDomainCommandZone DNS zone configuration supplied with an update-domain command.
type UpdateDomainCommandZone struct {
	// DNS service to provision, defaults to BASIC for new zone, otherwise the service of the existing managed zone
	Service *DNSService `json:"service,omitempty"`
	// The template to use, removes any existing records/master
	Template *string `json:"template,omitempty"`
	// Unless false, the zone is linked to the template
	Link *bool `json:"link,omitempty"`
	// The IP address of the (hidden) master, removes any existing records/template
	Master *string `json:"master,omitempty"`
	// DNSSEC signing service for zone
	DNSSEC *bool `json:"dnssec,omitempty"`
	// Used to convert a managed zone to unmanaged by specifying as 'false'
	Managed *bool `json:"managed,omitempty"`
}

// NewUpdateDomainCommandZone returns a UpdateDomainCommandZone with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateDomainCommandZone() *UpdateDomainCommandZone {
	this := UpdateDomainCommandZone{}
	return &this
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetService() DNSService {
	if o == nil || isNil(o.Service) {
		var ret DNSService
		return ret
	}
	return *o.Service
}

// SetService sets the Service field.
func (o *UpdateDomainCommandZone) SetService(v DNSService) {
	o.Service = &v
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetTemplate() string {
	if o == nil || isNil(o.Template) {
		var ret string
		return ret
	}
	return *o.Template
}

// SetTemplate sets the Template field.
func (o *UpdateDomainCommandZone) SetTemplate(v string) {
	o.Template = &v
}

// GetLink returns the Link field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetLink() bool {
	if o == nil || isNil(o.Link) {
		var ret bool
		return ret
	}
	return *o.Link
}

// SetLink sets the Link field.
func (o *UpdateDomainCommandZone) SetLink(v bool) {
	o.Link = &v
}

// GetMaster returns the Master field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetMaster() string {
	if o == nil || isNil(o.Master) {
		var ret string
		return ret
	}
	return *o.Master
}

// SetMaster sets the Master field.
func (o *UpdateDomainCommandZone) SetMaster(v string) {
	o.Master = &v
}

// GetDNSSEC returns the DNSSEC field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetDNSSEC() bool {
	if o == nil || isNil(o.DNSSEC) {
		var ret bool
		return ret
	}
	return *o.DNSSEC
}

// SetDNSSEC sets the DNSSEC field.
func (o *UpdateDomainCommandZone) SetDNSSEC(v bool) {
	o.DNSSEC = &v
}

// GetManaged returns the Managed field value if set, zero value otherwise.
func (o *UpdateDomainCommandZone) GetManaged() bool {
	if o == nil || isNil(o.Managed) {
		var ret bool
		return ret
	}
	return *o.Managed
}

// SetManaged sets the Managed field.
func (o *UpdateDomainCommandZone) SetManaged(v bool) {
	o.Managed = &v
}

func (o UpdateDomainCommandZone) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateDomainCommandZone) toMap() (map[string]interface{}, error) {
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
	if !isNil(o.Managed) {
		toSerialize["managed"] = o.Managed
	}
	return toSerialize, nil
}
