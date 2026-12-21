// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseDomain A domain and its registration details.
//
// The shape a `fields` selection answers with: Domain with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Domain and its guarantees back.
type SparseDomain struct {
	// The domain name
	DomainName *string `json:"domainName,omitempty"`
	// Domain contacts and their role
	Contacts []DomainContact `json:"contacts,omitempty"`
	// DNSSEC Key data for domain
	KeyData []KeyData `json:"keyData,omitempty"`
	// DNSSEC DS data for domain
	DSData []DSData `json:"dsData,omitempty"`
	// _Gateway_: The registry Repository Object Identifier
	Roid *string `json:"roid,omitempty"`
	// The domain status
	Status []DomainStatus `json:"status,omitempty"`
	// The auth code of the domain name
	Authcode *string `json:"authcode,omitempty"`
	// The date the domain was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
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
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// _Gateway_: The ID of the privacy contact at the registry for this domain when applicable
	PrivacyContactID *string `json:"privacyContactId,omitempty"`
	// Auto renewal period in months
	AutoRenewPeriod *int32 `json:"autoRenewPeriod,omitempty"`
	// _Gateway_: The premium category the domain is assigned to at the registry
	PremiumCategory *string     `json:"premiumCategory,omitempty"`
	Zone            *DomainZone `json:"zone,omitempty"`
	// The handle of the registrant contact
	Registrant *string `json:"registrant,omitempty"`
	// List of name servers used by the domain name
	NS []string `json:"ns,omitempty"`
	// List of child hosts created under the domain name
	ChildHosts []string `json:"childHosts,omitempty"`
	// _Gateway_: The registry account the domain name is in
	RegistryAccount *string `json:"registryAccount,omitempty"`
	// The registry of the domain name
	Registry *string `json:"registry,omitempty"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// Privacy protect enabled
	PrivacyProtect *bool `json:"privacyProtect,omitempty"`
	// If set to True, the domain is a premium domain where extra fees apply
	Premium *bool `json:"premium,omitempty"`
	// If set to True, the domain registered trough the gateway service
	Gateway *bool `json:"gateway,omitempty"`
}

// NewSparseDomain returns a SparseDomain with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseDomain() *SparseDomain {
	this := SparseDomain{}
	return &this
}

// GetDomainName returns the DomainName field value if set, zero value otherwise.
func (o *SparseDomain) GetDomainName() string {
	if o == nil || isNil(o.DomainName) {
		var ret string
		return ret
	}
	return *o.DomainName
}

// GetContacts returns the Contacts field value if set, zero value otherwise.
func (o *SparseDomain) GetContacts() []DomainContact {
	if o == nil || isNil(o.Contacts) {
		var ret []DomainContact
		return ret
	}
	return o.Contacts
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *SparseDomain) GetKeyData() []KeyData {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyData
		return ret
	}
	return o.KeyData
}

// GetDSData returns the DSData field value if set, zero value otherwise.
func (o *SparseDomain) GetDSData() []DSData {
	if o == nil || isNil(o.DSData) {
		var ret []DSData
		return ret
	}
	return o.DSData
}

// GetRoid returns the Roid field value if set, zero value otherwise.
func (o *SparseDomain) GetRoid() string {
	if o == nil || isNil(o.Roid) {
		var ret string
		return ret
	}
	return *o.Roid
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SparseDomain) GetStatus() []DomainStatus {
	if o == nil || isNil(o.Status) {
		var ret []DomainStatus
		return ret
	}
	return o.Status
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *SparseDomain) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseDomain) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetLastWDRPNotificationDate returns the LastWDRPNotificationDate field value if set, zero value otherwise.
func (o *SparseDomain) GetLastWDRPNotificationDate() time.Time {
	if o == nil || isNil(o.LastWDRPNotificationDate) {
		var ret time.Time
		return ret
	}
	return *o.LastWDRPNotificationDate
}

// GetLastERRPNotificationDate returns the LastERRPNotificationDate field value if set, zero value otherwise.
func (o *SparseDomain) GetLastERRPNotificationDate() time.Time {
	if o == nil || isNil(o.LastERRPNotificationDate) {
		var ret time.Time
		return ret
	}
	return *o.LastERRPNotificationDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseDomain) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SparseDomain) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetLanguageCode returns the LanguageCode field value if set, zero value otherwise.
func (o *SparseDomain) GetLanguageCode() string {
	if o == nil || isNil(o.LanguageCode) {
		var ret string
		return ret
	}
	return *o.LanguageCode
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *SparseDomain) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// GetPrivacyContactID returns the PrivacyContactID field value if set, zero value otherwise.
func (o *SparseDomain) GetPrivacyContactID() string {
	if o == nil || isNil(o.PrivacyContactID) {
		var ret string
		return ret
	}
	return *o.PrivacyContactID
}

// GetAutoRenewPeriod returns the AutoRenewPeriod field value if set, zero value otherwise.
func (o *SparseDomain) GetAutoRenewPeriod() int32 {
	if o == nil || isNil(o.AutoRenewPeriod) {
		var ret int32
		return ret
	}
	return *o.AutoRenewPeriod
}

// GetPremiumCategory returns the PremiumCategory field value if set, zero value otherwise.
func (o *SparseDomain) GetPremiumCategory() string {
	if o == nil || isNil(o.PremiumCategory) {
		var ret string
		return ret
	}
	return *o.PremiumCategory
}

// GetZone returns the Zone field value if set, zero value otherwise.
func (o *SparseDomain) GetZone() DomainZone {
	if o == nil || isNil(o.Zone) {
		var ret DomainZone
		return ret
	}
	return *o.Zone
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *SparseDomain) GetRegistrant() string {
	if o == nil || isNil(o.Registrant) {
		var ret string
		return ret
	}
	return *o.Registrant
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *SparseDomain) GetNS() []string {
	if o == nil || isNil(o.NS) {
		var ret []string
		return ret
	}
	return o.NS
}

// GetChildHosts returns the ChildHosts field value if set, zero value otherwise.
func (o *SparseDomain) GetChildHosts() []string {
	if o == nil || isNil(o.ChildHosts) {
		var ret []string
		return ret
	}
	return o.ChildHosts
}

// GetRegistryAccount returns the RegistryAccount field value if set, zero value otherwise.
func (o *SparseDomain) GetRegistryAccount() string {
	if o == nil || isNil(o.RegistryAccount) {
		var ret string
		return ret
	}
	return *o.RegistryAccount
}

// GetRegistry returns the Registry field value if set, zero value otherwise.
func (o *SparseDomain) GetRegistry() string {
	if o == nil || isNil(o.Registry) {
		var ret string
		return ret
	}
	return *o.Registry
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseDomain) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *SparseDomain) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// GetPremium returns the Premium field value if set, zero value otherwise.
func (o *SparseDomain) GetPremium() bool {
	if o == nil || isNil(o.Premium) {
		var ret bool
		return ret
	}
	return *o.Premium
}

// GetGateway returns the Gateway field value if set, zero value otherwise.
func (o *SparseDomain) GetGateway() bool {
	if o == nil || isNil(o.Gateway) {
		var ret bool
		return ret
	}
	return *o.Gateway
}

func (o SparseDomain) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseDomain) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.DomainName) {
		toSerialize["domainName"] = o.DomainName
	}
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
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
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
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.PrivacyContactID) {
		toSerialize["privacyContactId"] = o.PrivacyContactID
	}
	if !isNil(o.AutoRenewPeriod) {
		toSerialize["autoRenewPeriod"] = o.AutoRenewPeriod
	}
	if !isNil(o.PremiumCategory) {
		toSerialize["premiumCategory"] = o.PremiumCategory
	}
	if !isNil(o.Zone) {
		toSerialize["zone"] = o.Zone
	}
	if !isNil(o.Registrant) {
		toSerialize["registrant"] = o.Registrant
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.ChildHosts) {
		toSerialize["childHosts"] = o.ChildHosts
	}
	if !isNil(o.RegistryAccount) {
		toSerialize["registryAccount"] = o.RegistryAccount
	}
	if !isNil(o.Registry) {
		toSerialize["registry"] = o.Registry
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.PrivacyProtect) {
		toSerialize["privacyProtect"] = o.PrivacyProtect
	}
	if !isNil(o.Premium) {
		toSerialize["premium"] = o.Premium
	}
	if !isNil(o.Gateway) {
		toSerialize["gateway"] = o.Gateway
	}
	return toSerialize, nil
}
