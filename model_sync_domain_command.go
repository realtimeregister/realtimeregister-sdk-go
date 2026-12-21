// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SyncDomainCommand The command of a domain sync process.
type SyncDomainCommand struct {
	Customer                       *string    `json:"customer,omitempty"`
	RegistryName                   *string    `json:"registryName,omitempty"`
	RegistryAccountLoginName       *string    `json:"registryAccountLoginName,omitempty"`
	ExpiryDate                     *time.Time `json:"expiryDate,omitempty"`
	RegistryAccountContactID       *string    `json:"registryAccountContactId,omitempty"`
	AllowDeleteUnregisteredDomains *bool      `json:"allowDeleteUnregisteredDomains,omitempty"`
	Registrant                     *string    `json:"registrant,omitempty"`
	PrivacyProtect                 *bool      `json:"privacyProtect,omitempty"`
	Brand                          *string    `json:"brand,omitempty"`
	RedemptionPeriodEndDate        *time.Time `json:"redemptionPeriodEndDate,omitempty"`
	PendingDeletePeriodEndDate     *time.Time `json:"pendingDeletePeriodEndDate,omitempty"`
	AutoRenew                      *bool      `json:"autoRenew,omitempty"`
}

// NewSyncDomainCommand returns a SyncDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSyncDomainCommand() *SyncDomainCommand {
	this := SyncDomainCommand{}
	return &this
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetRegistryName returns the RegistryName field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetRegistryName() string {
	if o == nil || isNil(o.RegistryName) {
		var ret string
		return ret
	}
	return *o.RegistryName
}

// GetRegistryAccountLoginName returns the RegistryAccountLoginName field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetRegistryAccountLoginName() string {
	if o == nil || isNil(o.RegistryAccountLoginName) {
		var ret string
		return ret
	}
	return *o.RegistryAccountLoginName
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetRegistryAccountContactID returns the RegistryAccountContactID field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetRegistryAccountContactID() string {
	if o == nil || isNil(o.RegistryAccountContactID) {
		var ret string
		return ret
	}
	return *o.RegistryAccountContactID
}

// GetAllowDeleteUnregisteredDomains returns the AllowDeleteUnregisteredDomains field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetAllowDeleteUnregisteredDomains() bool {
	if o == nil || isNil(o.AllowDeleteUnregisteredDomains) {
		var ret bool
		return ret
	}
	return *o.AllowDeleteUnregisteredDomains
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetRegistrant() string {
	if o == nil || isNil(o.Registrant) {
		var ret string
		return ret
	}
	return *o.Registrant
}

// GetPrivacyProtect returns the PrivacyProtect field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetPrivacyProtect() bool {
	if o == nil || isNil(o.PrivacyProtect) {
		var ret bool
		return ret
	}
	return *o.PrivacyProtect
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetRedemptionPeriodEndDate returns the RedemptionPeriodEndDate field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetRedemptionPeriodEndDate() time.Time {
	if o == nil || isNil(o.RedemptionPeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.RedemptionPeriodEndDate
}

// GetPendingDeletePeriodEndDate returns the PendingDeletePeriodEndDate field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetPendingDeletePeriodEndDate() time.Time {
	if o == nil || isNil(o.PendingDeletePeriodEndDate) {
		var ret time.Time
		return ret
	}
	return *o.PendingDeletePeriodEndDate
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *SyncDomainCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

func (o SyncDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SyncDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.RegistryName) {
		toSerialize["registryName"] = o.RegistryName
	}
	if !isNil(o.RegistryAccountLoginName) {
		toSerialize["registryAccountLoginName"] = o.RegistryAccountLoginName
	}
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.RegistryAccountContactID) {
		toSerialize["registryAccountContactId"] = o.RegistryAccountContactID
	}
	if !isNil(o.AllowDeleteUnregisteredDomains) {
		toSerialize["allowDeleteUnregisteredDomains"] = o.AllowDeleteUnregisteredDomains
	}
	if !isNil(o.Registrant) {
		toSerialize["registrant"] = o.Registrant
	}
	if !isNil(o.PrivacyProtect) {
		toSerialize["privacyProtect"] = o.PrivacyProtect
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.RedemptionPeriodEndDate) {
		toSerialize["redemptionPeriodEndDate"] = o.RedemptionPeriodEndDate
	}
	if !isNil(o.PendingDeletePeriodEndDate) {
		toSerialize["pendingDeletePeriodEndDate"] = o.PendingDeletePeriodEndDate
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	return toSerialize, nil
}
