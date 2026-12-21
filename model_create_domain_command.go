// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateDomainCommand Command to create a domain.
type CreateDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The handle of the contact to use as registrant
	Registrant string `json:"registrant"`
	// For IDN domains, the TLD specific language code for the domain name
	LanguageCode *string `json:"languageCode,omitempty"`
	// Domain contacts and their role
	Contacts []DomainContact `json:"contacts,omitempty"`
	// List of name servers to use for the domain name
	NS []string `json:"ns,omitempty"`
	// DNS template to use for the domain name, transform an existing zone of the specified service into a managed zone or creates a new managed zone if not found. Vanity name servers can be specified on the "ns" field.
	Zone *CommandZone `json:"zone,omitempty"`
	// The auth code for the domain name
	Authcode *string `json:"authcode,omitempty"`
	// The initial registration period for the domain name in months, defaults to the minimum period allowed by the registry
	Period *int32 `json:"period,omitempty"`
	// If set to False, the domain will not be auto renewed upon expiration, defaults to True
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// DNSSEC Key data for domain
	KeyData []KeyData `json:"keyData,omitempty"`
	// If set to True, privacy protect will be enabled, defaults to the 'Privacy Protect' setting in your account
	PrivacyProtect *bool `json:"privacyProtect,omitempty"`
	// If set to True, contact validation will not be started. If validation is required before activation the domain will not be activated and get the PENDING_VALIDATION status. The domain will automatically be activated if validation is completed at a later time. This option cannot be used for TLD's that require pre validation.
	SkipValidation *bool `json:"skipValidation,omitempty"`
	// The launch phase the domain is to be registered in, this field is only required if the TLD is not in General Availability yet
	LaunchPhase *string `json:"launchPhase,omitempty"`
}

type _CreateDomainCommand CreateDomainCommand

// NewCreateDomainCommand returns a CreateDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateDomainCommand(registrant string) *CreateDomainCommand {
	this := CreateDomainCommand{}
	this.Registrant = registrant
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *CreateDomainCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// SetCustomer sets the Customer field.
func (o *CreateDomainCommand) SetCustomer(v string) {
	o.Customer = &v
}

// GetRegistrant returns the Registrant field value
func (o *CreateDomainCommand) GetRegistrant() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registrant
}

// SetRegistrant sets field value
func (o *CreateDomainCommand) SetRegistrant(v string) {
	o.Registrant = v
}

// GetLanguageCode returns the LanguageCode field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetLanguageCode() string {
	if o == nil || isNil(o.LanguageCode) {
		var ret string
		return ret
	}
	return *o.LanguageCode
}

// SetLanguageCode sets the LanguageCode field.
func (o *CreateDomainCommand) SetLanguageCode(v string) {
	o.LanguageCode = &v
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// SetContacts sets the Contacts field.
func (o *CreateDomainCommand) SetContacts(v []DomainContact) {
	o.Contacts = v
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// SetNS sets the NS field.
func (o *CreateDomainCommand) SetNS(v []string) {
	o.NS = v
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetZone() CommandZone {
	if o == nil || isNil(o.Zone) {
		var ret CommandZone
		return ret
	}
	return *o.Zone
}

// SetZone sets the Zone field.
func (o *CreateDomainCommand) SetZone(v CommandZone) {
	o.Zone = &v
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// SetAuthcode sets the Authcode field.
func (o *CreateDomainCommand) SetAuthcode(v string) {
	o.Authcode = &v
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// SetPeriod sets the Period field.
func (o *CreateDomainCommand) SetPeriod(v int32) {
	o.Period = &v
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// SetAutoRenew sets the AutoRenew field.
func (o *CreateDomainCommand) SetAutoRenew(v bool) {
	o.AutoRenew = &v
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// SetKeyData sets the KeyData field.
func (o *CreateDomainCommand) SetKeyData(v []KeyData) {
	o.KeyData = v
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// SetPrivacyProtect sets the PrivacyProtect field.
func (o *CreateDomainCommand) SetPrivacyProtect(v bool) {
	o.PrivacyProtect = &v
}

// GetSkipValidation returns the SkipValidation field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetSkipValidation() bool {
	if o == nil || isNil(o.SkipValidation) {
		var ret bool
		return ret
	}
	return *o.SkipValidation
}

// SetSkipValidation sets the SkipValidation field.
func (o *CreateDomainCommand) SetSkipValidation(v bool) {
	o.SkipValidation = &v
}

// GetLaunchPhase returns the LaunchPhase field value if set, zero value otherwise.
func (o *CreateDomainCommand) GetLaunchPhase() string {
	if o == nil || isNil(o.LaunchPhase) {
		var ret string
		return ret
	}
	return *o.LaunchPhase
}

// SetLaunchPhase sets the LaunchPhase field.
func (o *CreateDomainCommand) SetLaunchPhase(v string) {
	o.LaunchPhase = &v
}

func (o CreateDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	toSerialize["registrant"] = o.Registrant
	if !isNil(o.LanguageCode) {
		toSerialize["languageCode"] = o.LanguageCode
	}
	if !isNil(o.Contacts) {
		toSerialize["contacts"] = o.Contacts
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.Zone) {
		toSerialize["zone"] = o.Zone
	}
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	if !isNil(o.PrivacyProtect) {
		toSerialize["privacyProtect"] = o.PrivacyProtect
	}
	if !isNil(o.SkipValidation) {
		toSerialize["skipValidation"] = o.SkipValidation
	}
	if !isNil(o.LaunchPhase) {
		toSerialize["launchPhase"] = o.LaunchPhase
	}
	return toSerialize, nil
}

func (o *CreateDomainCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateDomainCommand := _CreateDomainCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateDomainCommand)

	if err != nil {
		return err
	}

	*o = CreateDomainCommand(varCreateDomainCommand)

	return err
}
