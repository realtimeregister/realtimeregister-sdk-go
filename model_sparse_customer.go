// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseCustomer A customer account
//
// The shape a `fields` selection answers with: Customer with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Customer and its guarantees back.
type SparseCustomer struct {
	// The customer handle
	Handle *string `json:"handle,omitempty"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The name of the person
	Name *string `json:"name,omitempty"`
	// The gender of the person
	Gender *Gender `json:"gender,omitempty"`
	// The address lines
	AddressLine []string `json:"addressLine,omitempty"`
	// The postal code
	PostalCode *string `json:"postalCode,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// The email address
	Email *string `json:"email,omitempty"`
	// The telephone number
	Voice *string `json:"voice,omitempty"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The VAT number
	VATNumber *string `json:"vatNumber,omitempty"`
	// The chamber of commerce number
	Coc *string `json:"coc,omitempty"`
	// Whether the customer account is active
	Active *bool `json:"active,omitempty"`
	// The date the customer was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the customer was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The names of the roles of the customer
	Roles []string `json:"roles,omitempty"`
	// The features enabled for the customer
	Features []CustomerFeature `json:"features,omitempty"`
	// Whether privacy protect is enabled by default on new domains
	DefaultPrivacyProtectSetting *PrivacyProtectSetting `json:"defaultPrivacyProtectSetting,omitempty"`
	// The handle of the abuse contact
	AbuseContact *string `json:"abuseContact,omitempty"`
	// The handle of the data protection officer
	DataProtectionOfficer *string `json:"dataProtectionOfficer,omitempty"`
	// The handle of the GDPR representative
	GDPRRepresentative *string `json:"gdprRepresentative,omitempty"`
	// Whether a domain in this account may be transferred to another registrant within the same account
	AllowInternalTransfer *bool `json:"allowInternalTransfer,omitempty"`
	// Whether the clientTransferProhibited status is added to new registrations and transfers
	AutoAddClientTransferProhibited *bool `json:"autoAddClientTransferProhibited,omitempty"`
	// The username or email address of the linked Plesk account
	PleskAccount *string `json:"pleskAccount,omitempty"`
	// The settings for webhook notifications
	WebhookSettings *WebhookSettings `json:"webhookSettings,omitempty"`
	// The names of the permissions granted by the roles of the customer
	Permissions []string `json:"permissions,omitempty"`
}

// NewSparseCustomer returns a SparseCustomer with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseCustomer() *SparseCustomer {
	this := SparseCustomer{}
	return &this
}

// GetHandle returns the Handle field value if set, zero value otherwise.
func (o *SparseCustomer) GetHandle() string {
	if o == nil || isNil(o.Handle) {
		var ret string
		return ret
	}
	return *o.Handle
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SparseCustomer) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseCustomer) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetGender returns the Gender field value if set, zero value otherwise.
func (o *SparseCustomer) GetGender() Gender {
	if o == nil || isNil(o.Gender) {
		var ret Gender
		return ret
	}
	return *o.Gender
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *SparseCustomer) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *SparseCustomer) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *SparseCustomer) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *SparseCustomer) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *SparseCustomer) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *SparseCustomer) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *SparseCustomer) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *SparseCustomer) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetVATNumber returns the VATNumber field value if set, zero value otherwise.
func (o *SparseCustomer) GetVATNumber() string {
	if o == nil || isNil(o.VATNumber) {
		var ret string
		return ret
	}
	return *o.VATNumber
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *SparseCustomer) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// GetActive returns the Active field value if set, zero value otherwise.
func (o *SparseCustomer) GetActive() bool {
	if o == nil || isNil(o.Active) {
		var ret bool
		return ret
	}
	return *o.Active
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseCustomer) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseCustomer) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetRoles returns the Roles field value if set, zero value otherwise.
func (o *SparseCustomer) GetRoles() []string {
	if o == nil || isNil(o.Roles) {
		var ret []string
		return ret
	}
	return o.Roles
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *SparseCustomer) GetFeatures() []CustomerFeature {
	if o == nil || isNil(o.Features) {
		var ret []CustomerFeature
		return ret
	}
	return o.Features
}

// GetDefaultPrivacyProtectSetting returns the DefaultPrivacyProtectSetting field value if set, zero value otherwise.
func (o *SparseCustomer) GetDefaultPrivacyProtectSetting() PrivacyProtectSetting {
	if o == nil || isNil(o.DefaultPrivacyProtectSetting) {
		var ret PrivacyProtectSetting
		return ret
	}
	return *o.DefaultPrivacyProtectSetting
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *SparseCustomer) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// GetDataProtectionOfficer returns the DataProtectionOfficer field value if set, zero value otherwise.
func (o *SparseCustomer) GetDataProtectionOfficer() string {
	if o == nil || isNil(o.DataProtectionOfficer) {
		var ret string
		return ret
	}
	return *o.DataProtectionOfficer
}

// GetGDPRRepresentative returns the GDPRRepresentative field value if set, zero value otherwise.
func (o *SparseCustomer) GetGDPRRepresentative() string {
	if o == nil || isNil(o.GDPRRepresentative) {
		var ret string
		return ret
	}
	return *o.GDPRRepresentative
}

// GetAllowInternalTransfer returns the AllowInternalTransfer field value if set, zero value otherwise.
func (o *SparseCustomer) GetAllowInternalTransfer() bool {
	if o == nil || isNil(o.AllowInternalTransfer) {
		var ret bool
		return ret
	}
	return *o.AllowInternalTransfer
}

// GetAutoAddClientTransferProhibited returns the AutoAddClientTransferProhibited field value if set, zero value otherwise.
func (o *SparseCustomer) GetAutoAddClientTransferProhibited() bool {
	if o == nil || isNil(o.AutoAddClientTransferProhibited) {
		var ret bool
		return ret
	}
	return *o.AutoAddClientTransferProhibited
}

// GetPleskAccount returns the PleskAccount field value if set, zero value otherwise.
func (o *SparseCustomer) GetPleskAccount() string {
	if o == nil || isNil(o.PleskAccount) {
		var ret string
		return ret
	}
	return *o.PleskAccount
}

// GetWebhookSettings returns the WebhookSettings field value if set, zero value otherwise.
func (o *SparseCustomer) GetWebhookSettings() WebhookSettings {
	if o == nil || isNil(o.WebhookSettings) {
		var ret WebhookSettings
		return ret
	}
	return *o.WebhookSettings
}

// GetPermissions returns the Permissions field value if set, zero value otherwise.
func (o *SparseCustomer) GetPermissions() []string {
	if o == nil || isNil(o.Permissions) {
		var ret []string
		return ret
	}
	return o.Permissions
}

func (o SparseCustomer) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseCustomer) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Handle) {
		toSerialize["handle"] = o.Handle
	}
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
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	if !isNil(o.Active) {
		toSerialize["active"] = o.Active
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Roles) {
		toSerialize["roles"] = o.Roles
	}
	if !isNil(o.Features) {
		toSerialize["features"] = o.Features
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
	if !isNil(o.Permissions) {
		toSerialize["permissions"] = o.Permissions
	}
	return toSerialize, nil
}
