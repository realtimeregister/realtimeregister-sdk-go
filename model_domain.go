// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Domain A domain and its registration details.
type Domain struct {
	// The domain name
	DomainName string `json:"domainName"`
	// Domain contacts and their role
	Contacts []DomainContact `json:"contacts,omitempty"`
	// DNSSEC Key data for domain
	KeyData []KeyData `json:"keyData,omitempty"`
	// DNSSEC DS data for domain
	DSData []DSData `json:"dsData,omitempty"`
	// _Gateway_: The registry Repository Object Identifier
	Roid *string `json:"roid,omitempty"`
	// The domain status
	Status []DomainStatus `json:"status"`
	// The auth code of the domain name
	Authcode *string `json:"authcode,omitempty"`
	// The date the domain was created
	CreatedDate time.Time `json:"createdDate"`
	// _Gateway_: The last WDRP notification date
	LastWDRPNotificationDate *time.Time `json:"lastWdrpNotificationDate,omitempty"`
	// _Gateway_: The last ERRP notification date
	LastERRPNotificationDate *time.Time `json:"lastErrpNotificationDate,omitempty"`
	// The date the domain was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The expiry date of the domain name, absent when the registry did not provide one
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// For IDN domains, the TLD specific language code of the domain name
	LanguageCode *string `json:"languageCode,omitempty"`
	// If set to False, the domain will not be auto renewed upon expiration
	AutoRenew bool `json:"autoRenew"`
	// _Gateway_: The ID of the privacy contact at the registry for this domain when applicable
	PrivacyContactID *string `json:"privacyContactId,omitempty"`
	// Auto renewal period in months
	AutoRenewPeriod int32 `json:"autoRenewPeriod"`
	// _Gateway_: The premium category the domain is assigned to at the registry
	PremiumCategory *string     `json:"premiumCategory,omitempty"`
	Zone            *DomainZone `json:"zone,omitempty"`
	// The handle of the registrant contact
	Registrant string `json:"registrant"`
	// List of name servers used by the domain name
	NS []string `json:"ns,omitempty"`
	// List of child hosts created under the domain name
	ChildHosts []string `json:"childHosts,omitempty"`
	// _Gateway_: The registry account the domain name is in
	RegistryAccount *string `json:"registryAccount,omitempty"`
	// The registry of the domain name
	Registry string `json:"registry"`
	// The customer handle
	Customer string `json:"customer"`
	// Privacy protect enabled
	PrivacyProtect bool `json:"privacyProtect"`
	// If set to True, the domain is a premium domain where extra fees apply
	Premium bool `json:"premium"`
	// If set to True, the domain registered trough the gateway service
	Gateway bool `json:"gateway"`
}

type _Domain Domain

// NewDomain returns a Domain with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomain(domainName string, status []DomainStatus, createdDate time.Time, autoRenew bool, autoRenewPeriod int32, registrant string, registry string, customer string, privacyProtect bool, premium bool, gateway bool) *Domain {
	this := Domain{}
	this.DomainName = domainName
	this.Status = status
	this.CreatedDate = createdDate
	this.AutoRenew = autoRenew
	this.AutoRenewPeriod = autoRenewPeriod
	this.Registrant = registrant
	this.Registry = registry
	this.Customer = customer
	this.PrivacyProtect = privacyProtect
	this.Premium = premium
	this.Gateway = gateway
	return &this
}

// GetDomainName returns the DomainName field value
func (o *Domain) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *Domain) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *Domain) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// GetDSData returns the DSData field value if set, zero value otherwise.
func (o *Domain) GetDSData() []DSData {
	if o == nil || isNil(o.DSData) {
		var ret []DSData
		return ret
	}
	return o.DSData
}

// GetRoid returns the Roid field value if set, zero value otherwise.
func (o *Domain) GetRoid() string {
	if o == nil || isNil(o.Roid) {
		var ret string
		return ret
	}
	return *o.Roid
}

// GetStatus returns the Status field value
func (o *Domain) GetStatus() []DomainStatus {
	if o == nil {
		var ret []DomainStatus
		return ret
	}

	return o.Status
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *Domain) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetCreatedDate returns the CreatedDate field value
func (o *Domain) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetLastWDRPNotificationDate returns the LastWDRPNotificationDate field value if set, zero value otherwise.
func (o *Domain) GetLastWDRPNotificationDate() time.Time {
	if o == nil || isNil(o.LastWDRPNotificationDate) {
		var ret time.Time
		return ret
	}
	return *o.LastWDRPNotificationDate
}

// GetLastERRPNotificationDate returns the LastERRPNotificationDate field value if set, zero value otherwise.
func (o *Domain) GetLastERRPNotificationDate() time.Time {
	if o == nil || isNil(o.LastERRPNotificationDate) {
		var ret time.Time
		return ret
	}
	return *o.LastERRPNotificationDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Domain) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *Domain) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetLanguageCode returns the LanguageCode field value if set, zero value otherwise.
func (o *Domain) GetLanguageCode() string {
	if o == nil || isNil(o.LanguageCode) {
		var ret string
		return ret
	}
	return *o.LanguageCode
}

// GetAutoRenew returns the AutoRenew field value
func (o *Domain) GetAutoRenew() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.AutoRenew
}

// GetPrivacyContactID returns the PrivacyContactID field value if set, zero value otherwise.
func (o *Domain) GetPrivacyContactID() string {
	if o == nil || isNil(o.PrivacyContactID) {
		var ret string
		return ret
	}
	return *o.PrivacyContactID
}

// GetAutoRenewPeriod returns the AutoRenewPeriod field value
func (o *Domain) GetAutoRenewPeriod() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.AutoRenewPeriod
}

// GetPremiumCategory returns the PremiumCategory field value if set, zero value otherwise.
func (o *Domain) GetPremiumCategory() string {
	if o == nil || isNil(o.PremiumCategory) {
		var ret string
		return ret
	}
	return *o.PremiumCategory
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *Domain) GetZone() DomainZone {
	if o == nil || isNil(o.Zone) {
		var ret DomainZone
		return ret
	}
	return *o.Zone
}

// GetRegistrant returns the Registrant field value
func (o *Domain) GetRegistrant() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registrant
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *Domain) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetChildHosts returns the ChildHosts field value if set, zero value otherwise.
func (o *Domain) GetChildHosts() []string {
	if o == nil || isNil(o.ChildHosts) {
		var ret []string
		return ret
	}
	return o.ChildHosts
}

// GetRegistryAccount returns the RegistryAccount field value if set, zero value otherwise.
func (o *Domain) GetRegistryAccount() string {
	if o == nil || isNil(o.RegistryAccount) {
		var ret string
		return ret
	}
	return *o.RegistryAccount
}

// GetRegistry returns the Registry field value
func (o *Domain) GetRegistry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Registry
}

// GetCustomer returns the Customer field value
func (o *Domain) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetPrivacyProtect returns the PrivacyProtect field value
func (o *Domain) GetPrivacyProtect() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.PrivacyProtect
}

// GetPremium returns the Premium field value
func (o *Domain) GetPremium() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Premium
}

// GetGateway returns the Gateway field value
func (o *Domain) GetGateway() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Gateway
}

func (o Domain) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Domain) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.Contacts) {
		toSerialize["contacts"] = o.Contacts
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	if !isNil(o.DSData) {
		toSerialize["dsData"] = o.DSData
	}
	if !isNil(o.Roid) {
		toSerialize["roid"] = o.Roid
	}
	toSerialize["status"] = o.Status
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.LastWDRPNotificationDate) {
		toSerialize["lastWdrpNotificationDate"] = o.LastWDRPNotificationDate
	}
	if !isNil(o.LastERRPNotificationDate) {
		toSerialize["lastErrpNotificationDate"] = o.LastERRPNotificationDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.LanguageCode) {
		toSerialize["languageCode"] = o.LanguageCode
	}
	toSerialize["autoRenew"] = o.AutoRenew
	if !isNil(o.PrivacyContactID) {
		toSerialize["privacyContactId"] = o.PrivacyContactID
	}
	toSerialize["autoRenewPeriod"] = o.AutoRenewPeriod
	if !isNil(o.PremiumCategory) {
		toSerialize["premiumCategory"] = o.PremiumCategory
	}
	if !isNil(o.Zone) {
		toSerialize["zone"] = o.Zone
	}
	toSerialize["registrant"] = o.Registrant
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.ChildHosts) {
		toSerialize["childHosts"] = o.ChildHosts
	}
	if !isNil(o.RegistryAccount) {
		toSerialize["registryAccount"] = o.RegistryAccount
	}
	toSerialize["registry"] = o.Registry
	toSerialize["customer"] = o.Customer
	toSerialize["privacyProtect"] = o.PrivacyProtect
	toSerialize["premium"] = o.Premium
	toSerialize["gateway"] = o.Gateway
	return toSerialize, nil
}

func (o *Domain) UnmarshalJSON(data []byte) (err error) {
	varDomain := _Domain{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomain)

	if err != nil {
		return err
	}

	*o = Domain(varDomain)

	return err
}
