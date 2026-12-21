// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateCustomerCommand The command of a customer update process.
type UpdateCustomerCommand struct {
	Organization                    *string                `json:"organization,omitempty"`
	Name                            *string                `json:"name,omitempty"`
	Gender                          *Gender                `json:"gender,omitempty"`
	AddressLine                     []string               `json:"addressLine,omitempty"`
	PostalCode                      *string                `json:"postalCode,omitempty"`
	City                            *string                `json:"city,omitempty"`
	State                           *string                `json:"state,omitempty"`
	Country                         *string                `json:"country,omitempty"`
	Email                           *string                `json:"email,omitempty"`
	Voice                           *string                `json:"voice,omitempty"`
	Fax                             *string                `json:"fax,omitempty"`
	VATNumber                       *string                `json:"vatNumber,omitempty"`
	Roles                           []string               `json:"roles,omitempty"`
	Coc                             *string                `json:"coc,omitempty"`
	Features                        []CustomerFeature      `json:"features,omitempty"`
	Properties                      map[string]string      `json:"properties,omitempty"`
	SendERRPNotifications           *bool                  `json:"sendErrpNotifications,omitempty"`
	DefaultPrivacyProtectSetting    *PrivacyProtectSetting `json:"defaultPrivacyProtectSetting,omitempty"`
	AbuseContact                    *string                `json:"abuseContact,omitempty"`
	DataProtectionOfficer           *string                `json:"dataProtectionOfficer,omitempty"`
	GDPRRepresentative              *string                `json:"gdprRepresentative,omitempty"`
	ConcurrencyLimit                *int32                 `json:"concurrencyLimit,omitempty"`
	AllowInternalTransfer           *bool                  `json:"allowInternalTransfer,omitempty"`
	AutoAddClientTransferProhibited *bool                  `json:"autoAddClientTransferProhibited,omitempty"`
	PleskAccount                    *string                `json:"pleskAccount,omitempty"`
	WebhookSettings                 *WebhookSettings       `json:"webhookSettings,omitempty"`
}

// NewUpdateCustomerCommand returns a UpdateCustomerCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateCustomerCommand() *UpdateCustomerCommand {
	this := UpdateCustomerCommand{}
	return &this
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetGender returns the Gender field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetGender() Gender {
	if o == nil || isNil(o.Gender) {
		var ret Gender
		return ret
	}
	return *o.Gender
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetVATNumber returns the VATNumber field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetVATNumber() string {
	if o == nil || isNil(o.VATNumber) {
		var ret string
		return ret
	}
	return *o.VATNumber
}

// GetRoles returns the Roles field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetRoles() []string {
	if o == nil || isNil(o.Roles) {
		var ret []string
		return ret
	}
	return o.Roles
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetFeatures() []CustomerFeature {
	if o == nil || isNil(o.Features) {
		var ret []CustomerFeature
		return ret
	}
	return o.Features
}

// GetProperties returns the Properties field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetProperties() map[string]string {
	if o == nil || isNil(o.Properties) {
		var ret map[string]string
		return ret
	}
	return o.Properties
}

// GetSendERRPNotifications returns the SendERRPNotifications field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetSendERRPNotifications() bool {
	if o == nil || isNil(o.SendERRPNotifications) {
		var ret bool
		return ret
	}
	return *o.SendERRPNotifications
}

// GetDefaultPrivacyProtectSetting returns the DefaultPrivacyProtectSetting field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetDefaultPrivacyProtectSetting() PrivacyProtectSetting {
	if o == nil || isNil(o.DefaultPrivacyProtectSetting) {
		var ret PrivacyProtectSetting
		return ret
	}
	return *o.DefaultPrivacyProtectSetting
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// GetDataProtectionOfficer returns the DataProtectionOfficer field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetDataProtectionOfficer() string {
	if o == nil || isNil(o.DataProtectionOfficer) {
		var ret string
		return ret
	}
	return *o.DataProtectionOfficer
}

// GetGDPRRepresentative returns the GDPRRepresentative field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetGDPRRepresentative() string {
	if o == nil || isNil(o.GDPRRepresentative) {
		var ret string
		return ret
	}
	return *o.GDPRRepresentative
}

// GetConcurrencyLimit returns the ConcurrencyLimit field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetConcurrencyLimit() int32 {
	if o == nil || isNil(o.ConcurrencyLimit) {
		var ret int32
		return ret
	}
	return *o.ConcurrencyLimit
}

// GetAllowInternalTransfer returns the AllowInternalTransfer field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetAllowInternalTransfer() bool {
	if o == nil || isNil(o.AllowInternalTransfer) {
		var ret bool
		return ret
	}
	return *o.AllowInternalTransfer
}

// GetAutoAddClientTransferProhibited returns the AutoAddClientTransferProhibited field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetAutoAddClientTransferProhibited() bool {
	if o == nil || isNil(o.AutoAddClientTransferProhibited) {
		var ret bool
		return ret
	}
	return *o.AutoAddClientTransferProhibited
}

// GetPleskAccount returns the PleskAccount field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetPleskAccount() string {
	if o == nil || isNil(o.PleskAccount) {
		var ret string
		return ret
	}
	return *o.PleskAccount
}

// GetWebhookSettings returns the WebhookSettings field value if set, zero value otherwise.
func (o *UpdateCustomerCommand) GetWebhookSettings() WebhookSettings {
	if o == nil || isNil(o.WebhookSettings) {
		var ret WebhookSettings
		return ret
	}
	return *o.WebhookSettings
}

func (o UpdateCustomerCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateCustomerCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Gender) {
		toSerialize["gender"] = o.Gender
	}
	if !isNil(o.AddressLine) {
		toSerialize["addressLine"] = o.AddressLine
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.VATNumber) {
		toSerialize["vatNumber"] = o.VATNumber
	}
	if !isNil(o.Roles) {
		toSerialize["roles"] = o.Roles
	}
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	if !isNil(o.Features) {
		toSerialize["features"] = o.Features
	}
	if !isNil(o.Properties) {
		toSerialize["properties"] = o.Properties
	}
	if !isNil(o.SendERRPNotifications) {
		toSerialize["sendErrpNotifications"] = o.SendERRPNotifications
	}
	if !isNil(o.DefaultPrivacyProtectSetting) {
		toSerialize["defaultPrivacyProtectSetting"] = o.DefaultPrivacyProtectSetting
	}
	if !isNil(o.AbuseContact) {
		toSerialize["abuseContact"] = o.AbuseContact
	}
	if !isNil(o.DataProtectionOfficer) {
		toSerialize["dataProtectionOfficer"] = o.DataProtectionOfficer
	}
	if !isNil(o.GDPRRepresentative) {
		toSerialize["gdprRepresentative"] = o.GDPRRepresentative
	}
	if !isNil(o.ConcurrencyLimit) {
		toSerialize["concurrencyLimit"] = o.ConcurrencyLimit
	}
	if !isNil(o.AllowInternalTransfer) {
		toSerialize["allowInternalTransfer"] = o.AllowInternalTransfer
	}
	if !isNil(o.AutoAddClientTransferProhibited) {
		toSerialize["autoAddClientTransferProhibited"] = o.AutoAddClientTransferProhibited
	}
	if !isNil(o.PleskAccount) {
		toSerialize["pleskAccount"] = o.PleskAccount
	}
	if !isNil(o.WebhookSettings) {
		toSerialize["webhookSettings"] = o.WebhookSettings
	}
	return toSerialize, nil
}
