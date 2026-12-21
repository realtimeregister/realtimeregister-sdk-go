// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DomainInfo A domain as known at the registry
type DomainInfo struct {
	// Domain name
	DomainName string `json:"domainName"`
	// The registration period of the domain in months
	Period *int32 `json:"period,omitempty"`
	// Name servers
	NS []HostInfo `json:"ns,omitempty"`
	// Child hosts, some registries do not list all child hosts if there are many
	ChildHosts []HostInfo `json:"childHosts,omitempty"`
	// Domain id at registry
	RegistryDomainID *string `json:"registryDomainId,omitempty"`
	// Created date
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// Expiry date
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// Updated date
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// Transfer date
	TransferDate *time.Time `json:"transferDate,omitempty"`
	// Last outgoing transfer date
	LastOutgoingTransferDate *time.Time `json:"lastOutgoingTransferDate,omitempty"`
	// Last incoming transfer date
	LastIncomingTransferDate *time.Time `json:"lastIncomingTransferDate,omitempty"`
	// Redemption period end date
	RedemptionPeriodEndDate *time.Time `json:"redemptionPeriodEndDate,omitempty"`
	// Pending delete period end date
	PendingDeletePeriodEndDate *time.Time `json:"pendingDeletePeriodEndDate,omitempty"`
	// Auto renew grace period end date
	AutoRenewGracePeriodEndDate *time.Time `json:"autoRenewGracePeriodEndDate,omitempty"`
	// Renew grace period end date
	RenewGracePeriodEndDate *time.Time `json:"renewGracePeriodEndDate,omitempty"`
	// Add grace period end date
	AddGracePeriodEndDate *time.Time `json:"addGracePeriodEndDate,omitempty"`
	// Transfer grace period end date
	TransferGracePeriodEndDate *time.Time `json:"transferGracePeriodEndDate,omitempty"`
	// Transfer prohibited period end date
	TransferProhibitedPeriodEndDate *time.Time `json:"transferProhibitedPeriodEndDate,omitempty"`
	// Registrar which domain is registered with.
	Registrar *string `json:"registrar,omitempty"`
	// Previous registrar which domain used to be registered with.
	LastRegistrar *string `json:"lastRegistrar,omitempty"`
	// The status of a domain
	Status []DomainStatus `json:"status,omitempty"`
	// Languagecode of domain
	LanguageCode *string `json:"languageCode,omitempty"`
	// Whether domain is being automatically renewed.
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// Authcode validity end date
	AuthCodeValidEndDate *time.Time `json:"authCodeValidEndDate,omitempty"`
	// Auto renewal period in months
	AutoRenewPeriod *int32 `json:"autoRenewPeriod,omitempty"`
	// Domain contacts
	DomainContacts []DomainContactInfo `json:"domainContacts,omitempty"`
	// Registrant contact
	Registrant *ContactInfo `json:"registrant,omitempty"`
	// Authcode of domain. When a invalid auth code is supplied but it is possible to query the domain we will do that, except when type=AUTHCODE on the request. This means the supplied auth code is only valid when the response contains the same auth code.
	Authcode *string `json:"authcode,omitempty"`
	// Key data
	KeyData []KeyDataInfo `json:"keyData,omitempty"`
}

type _DomainInfo DomainInfo

// NewDomainInfo returns a DomainInfo with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainInfo(domainName string) *DomainInfo {
	this := DomainInfo{}
	this.DomainName = domainName
	return &this
}

// GetDomainName returns the DomainName field value
func (o *DomainInfo) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *DomainInfo) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// GetNS returns the NS field value if set, zero value otherwise.
func (o *DomainInfo) GetNS() []HostInfo {
	if o == nil || isNil(o.NS) {
		var ret []HostInfo
		return ret
	}
	return o.NS
}

// GetChildHosts returns the ChildHosts field value if set, zero value otherwise.
func (o *DomainInfo) GetChildHosts() []HostInfo {
	if o == nil || isNil(o.ChildHosts) {
		var ret []HostInfo
		return ret
	}
	return o.ChildHosts
}

// GetRegistryDomainID returns the RegistryDomainID field value if set, zero value otherwise.
func (o *DomainInfo) GetRegistryDomainID() string {
	if o == nil || isNil(o.RegistryDomainID) {
		var ret string
		return ret
	}
	return *o.RegistryDomainID
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *DomainInfo) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *DomainInfo) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *DomainInfo) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetTransferDate returns the TransferDate field value if set, zero value otherwise.
func (o *DomainInfo) GetTransferDate() time.Time {
	if o == nil || isNil(o.TransferDate) {
		var ret time.Time
		return ret
	}
	return *o.TransferDate
}

// GetLastOutgoingTransferDate returns the LastOutgoingTransferDate field value if set, zero value otherwise.
func (o *DomainInfo) GetLastOutgoingTransferDate() time.Time {
	if o == nil || isNil(o.LastOutgoingTransferDate) {
		var ret time.Time
		return ret
	}
	return *o.LastOutgoingTransferDate
}

// GetLastIncomingTransferDate returns the LastIncomingTransferDate field value if set, zero value otherwise.
func (o *DomainInfo) GetLastIncomingTransferDate() time.Time {
	if o == nil || isNil(o.LastIncomingTransferDate) {
		var ret time.Time
		return ret
	}
	return *o.LastIncomingTransferDate
}

// GetRedemptionPeriodEndDate returns the RedemptionPeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetRedemptionPeriodEndDate() time.Time {
	if o == nil || isNil(o.RedemptionPeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.RedemptionPeriodEndDate
}

// GetPendingDeletePeriodEndDate returns the PendingDeletePeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetPendingDeletePeriodEndDate() time.Time {
	if o == nil || isNil(o.PendingDeletePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.PendingDeletePeriodEndDate
}

// GetAutoRenewGracePeriodEndDate returns the AutoRenewGracePeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetAutoRenewGracePeriodEndDate() time.Time {
	if o == nil || isNil(o.AutoRenewGracePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.AutoRenewGracePeriodEndDate
}

// GetRenewGracePeriodEndDate returns the RenewGracePeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetRenewGracePeriodEndDate() time.Time {
	if o == nil || isNil(o.RenewGracePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.RenewGracePeriodEndDate
}

// GetAddGracePeriodEndDate returns the AddGracePeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetAddGracePeriodEndDate() time.Time {
	if o == nil || isNil(o.AddGracePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.AddGracePeriodEndDate
}

// GetTransferGracePeriodEndDate returns the TransferGracePeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetTransferGracePeriodEndDate() time.Time {
	if o == nil || isNil(o.TransferGracePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.TransferGracePeriodEndDate
}

// GetTransferProhibitedPeriodEndDate returns the TransferProhibitedPeriodEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetTransferProhibitedPeriodEndDate() time.Time {
	if o == nil || isNil(o.TransferProhibitedPeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.TransferProhibitedPeriodEndDate
}

// GetRegistrar returns the Registrar field value if set, zero value otherwise.
func (o *DomainInfo) GetRegistrar() string {
	if o == nil || isNil(o.Registrar) {
		var ret string
		return ret
	}
	return *o.Registrar
}

// GetLastRegistrar returns the LastRegistrar field value if set, zero value otherwise.
func (o *DomainInfo) GetLastRegistrar() string {
	if o == nil || isNil(o.LastRegistrar) {
		var ret string
		return ret
	}
	return *o.LastRegistrar
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *DomainInfo) GetStatus() []DomainStatus {
	if o == nil || isNil(o.Status) {
		var ret []DomainStatus
		return ret
	}
	return o.Status
}

// GetLanguageCode returns the LanguageCode field value if set, zero value otherwise.
func (o *DomainInfo) GetLanguageCode() string {
	if o == nil || isNil(o.LanguageCode) {
		var ret string
		return ret
	}
	return *o.LanguageCode
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *DomainInfo) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// GetAuthCodeValidEndDate returns the AuthCodeValidEndDate field value if set, zero value otherwise.
func (o *DomainInfo) GetAuthCodeValidEndDate() time.Time {
	if o == nil || isNil(o.AuthCodeValidEndDate) {
		var ret time.Time
		return ret
	}
	return *o.AuthCodeValidEndDate
}

// GetAutoRenewPeriod returns the AutoRenewPeriod field value if set, zero value otherwise.
func (o *DomainInfo) GetAutoRenewPeriod() int32 {
	if o == nil || isNil(o.AutoRenewPeriod) {
		var ret int32
		return ret
	}
	return *o.AutoRenewPeriod
}

// GetDomainContacts returns the DomainContacts field value if set, zero value otherwise.
func (o *DomainInfo) GetDomainContacts() []DomainContactInfo {
	if o == nil || isNil(o.DomainContacts) {
		var ret []DomainContactInfo
		return ret
	}
	return o.DomainContacts
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *DomainInfo) GetRegistrant() ContactInfo {
	if o == nil || isNil(o.Registrant) {
		var ret ContactInfo
		return ret
	}
	return *o.Registrant
}

// GetAuthcode returns the Authcode field value if set, zero value otherwise.
func (o *DomainInfo) GetAuthcode() string {
	if o == nil || isNil(o.Authcode) {
		var ret string
		return ret
	}
	return *o.Authcode
}

// GetKeyData returns the KeyData field value if set, zero value otherwise.
func (o *DomainInfo) GetKeyData() []KeyDataInfo {
	if o == nil || isNil(o.KeyData) {
		var ret []KeyDataInfo
		return ret
	}
	return o.KeyData
}

func (o DomainInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainInfo) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	if !isNil(o.NS) {
		toSerialize["ns"] = o.NS
	}
	if !isNil(o.ChildHosts) {
		toSerialize["childHosts"] = o.ChildHosts
	}
	if !isNil(o.RegistryDomainID) {
		toSerialize["registryDomainId"] = o.RegistryDomainID
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.TransferDate) {
		toSerialize["transferDate"] = o.TransferDate
	}
	if !isNil(o.LastOutgoingTransferDate) {
		toSerialize["lastOutgoingTransferDate"] = o.LastOutgoingTransferDate
	}
	if !isNil(o.LastIncomingTransferDate) {
		toSerialize["lastIncomingTransferDate"] = o.LastIncomingTransferDate
	}
	if !isNil(o.RedemptionPeriodEndDate) {
		toSerialize["redemptionPeriodEndDate"] = o.RedemptionPeriodEndDate
	}
	if !isNil(o.PendingDeletePeriodEndDate) {
		toSerialize["pendingDeletePeriodEndDate"] = o.PendingDeletePeriodEndDate
	}
	if !isNil(o.AutoRenewGracePeriodEndDate) {
		toSerialize["autoRenewGracePeriodEndDate"] = o.AutoRenewGracePeriodEndDate
	}
	if !isNil(o.RenewGracePeriodEndDate) {
		toSerialize["renewGracePeriodEndDate"] = o.RenewGracePeriodEndDate
	}
	if !isNil(o.AddGracePeriodEndDate) {
		toSerialize["addGracePeriodEndDate"] = o.AddGracePeriodEndDate
	}
	if !isNil(o.TransferGracePeriodEndDate) {
		toSerialize["transferGracePeriodEndDate"] = o.TransferGracePeriodEndDate
	}
	if !isNil(o.TransferProhibitedPeriodEndDate) {
		toSerialize["transferProhibitedPeriodEndDate"] = o.TransferProhibitedPeriodEndDate
	}
	if !isNil(o.Registrar) {
		toSerialize["registrar"] = o.Registrar
	}
	if !isNil(o.LastRegistrar) {
		toSerialize["lastRegistrar"] = o.LastRegistrar
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.LanguageCode) {
		toSerialize["languageCode"] = o.LanguageCode
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.AuthCodeValidEndDate) {
		toSerialize["authCodeValidEndDate"] = o.AuthCodeValidEndDate
	}
	if !isNil(o.AutoRenewPeriod) {
		toSerialize["autoRenewPeriod"] = o.AutoRenewPeriod
	}
	if !isNil(o.DomainContacts) {
		toSerialize["domainContacts"] = o.DomainContacts
	}
	if !isNil(o.Registrant) {
		toSerialize["registrant"] = o.Registrant
	}
	if !isNil(o.Authcode) {
		toSerialize["authcode"] = o.Authcode
	}
	if !isNil(o.KeyData) {
		toSerialize["keyData"] = o.KeyData
	}
	return toSerialize, nil
}

func (o *DomainInfo) UnmarshalJSON(data []byte) (err error) {
	varDomainInfo := _DomainInfo{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainInfo)

	if err != nil {
		return err
	}

	*o = DomainInfo(varDomainInfo)

	return err
}
