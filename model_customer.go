// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Customer A customer account
type Customer struct {
	// The customer handle
	Handle string `json:"handle"`
	// The name of the organization
	Organization string `json:"organization"`
	// The name of the person
	Name string `json:"name"`
	// The gender of the person
	Gender Gender `json:"gender"`
	// The address lines
	AddressLine []string `json:"addressLine"`
	// The postal code
	PostalCode string `json:"postalCode"`
	// The city
	City string `json:"city"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country string `json:"country"`
	// The email address
	Email string `json:"email"`
	// The telephone number
	Voice string `json:"voice"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The VAT number
	VATNumber *string `json:"vatNumber,omitempty"`
	// The chamber of commerce number
	Coc *string `json:"coc,omitempty"`
	// Whether the customer account is active
	Active bool `json:"active"`
	// The date the customer was created
	CreatedDate time.Time `json:"createdDate"`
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

type _Customer Customer

// NewCustomer returns a Customer with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCustomer(handle string, organization string, name string, gender Gender, addressLine []string, postalCode string, city string, country string, email string, voice string, active bool, createdDate time.Time) *Customer {
	this := Customer{}
	this.Handle = handle
	this.Organization = organization
	this.Name = name
	this.Gender = gender
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	this.Active = active
	this.CreatedDate = createdDate
	return &this
}

// GetHandle returns the Handle field value
func (o *Customer) GetHandle() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Handle
}

// GetOrganization returns the Organization field value
func (o *Customer) GetOrganization() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Organization
}

// GetName returns the Name field value
func (o *Customer) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetGender returns the Gender field value
func (o *Customer) GetGender() Gender {
	if o == nil {
		var ret Gender
		return ret
	}

	return o.Gender
}

// GetAddressLine returns the AddressLine field value
func (o *Customer) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value
func (o *Customer) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// GetCity returns the City field value
func (o *Customer) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *Customer) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value
func (o *Customer) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// GetEmail returns the Email field value
func (o *Customer) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// GetVoice returns the Voice field value
func (o *Customer) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *Customer) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetVATNumber returns the VATNumber field value if set, zero value otherwise.
func (o *Customer) GetVATNumber() string {
	if o == nil || isNil(o.VATNumber) {
		var ret string
		return ret
	}
	return *o.VATNumber
}

// GetCoc returns the Coc field value if set, zero value otherwise.
func (o *Customer) GetCoc() string {
	if o == nil || isNil(o.Coc) {
		var ret string
		return ret
	}
	return *o.Coc
}

// GetActive returns the Active field value
func (o *Customer) GetActive() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Active
}

// GetCreatedDate returns the CreatedDate field value
func (o *Customer) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Customer) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetRoles returns the Roles field value if set, zero value otherwise.
func (o *Customer) GetRoles() []string {
	if o == nil || isNil(o.Roles) {
		var ret []string
		return ret
	}
	return o.Roles
}

// GetFeatures returns the Features field value if set, zero value otherwise.
func (o *Customer) GetFeatures() []CustomerFeature {
	if o == nil || isNil(o.Features) {
		var ret []CustomerFeature
		return ret
	}
	return o.Features
}

// GetDefaultPrivacyProtectSetting returns the DefaultPrivacyProtectSetting field value if set, zero value otherwise.
func (o *Customer) GetDefaultPrivacyProtectSetting() PrivacyProtectSetting {
	if o == nil || isNil(o.DefaultPrivacyProtectSetting) {
		var ret PrivacyProtectSetting
		return ret
	}
	return *o.DefaultPrivacyProtectSetting
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *Customer) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// GetDataProtectionOfficer returns the DataProtectionOfficer field value if set, zero value otherwise.
func (o *Customer) GetDataProtectionOfficer() string {
	if o == nil || isNil(o.DataProtectionOfficer) {
		var ret string
		return ret
	}
	return *o.DataProtectionOfficer
}

// GetGDPRRepresentative returns the GDPRRepresentative field value if set, zero value otherwise.
func (o *Customer) GetGDPRRepresentative() string {
	if o == nil || isNil(o.GDPRRepresentative) {
		var ret string
		return ret
	}
	return *o.GDPRRepresentative
}

// GetAllowInternalTransfer returns the AllowInternalTransfer field value if set, zero value otherwise.
func (o *Customer) GetAllowInternalTransfer() bool {
	if o == nil || isNil(o.AllowInternalTransfer) {
		var ret bool
		return ret
	}
	return *o.AllowInternalTransfer
}

// GetAutoAddClientTransferProhibited returns the AutoAddClientTransferProhibited field value if set, zero value otherwise.
func (o *Customer) GetAutoAddClientTransferProhibited() bool {
	if o == nil || isNil(o.AutoAddClientTransferProhibited) {
		var ret bool
		return ret
	}
	return *o.AutoAddClientTransferProhibited
}

// GetPleskAccount returns the PleskAccount field value if set, zero value otherwise.
func (o *Customer) GetPleskAccount() string {
	if o == nil || isNil(o.PleskAccount) {
		var ret string
		return ret
	}
	return *o.PleskAccount
}

// GetWebhookSettings returns the WebhookSettings field value if set, zero value otherwise.
func (o *Customer) GetWebhookSettings() WebhookSettings {
	if o == nil || isNil(o.WebhookSettings) {
		var ret WebhookSettings
		return ret
	}
	return *o.WebhookSettings
}

// GetPermissions returns the Permissions field value if set, zero value otherwise.
func (o *Customer) GetPermissions() []string {
	if o == nil || isNil(o.Permissions) {
		var ret []string
		return ret
	}
	return o.Permissions
}

func (o Customer) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Customer) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["handle"] = o.Handle
	toSerialize["organization"] = o.Organization
	toSerialize["name"] = o.Name
	toSerialize["gender"] = o.Gender
	toSerialize["addressLine"] = o.AddressLine
	toSerialize["postalCode"] = o.PostalCode
	toSerialize["city"] = o.City
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	toSerialize["country"] = o.Country
	toSerialize["email"] = o.Email
	toSerialize["voice"] = o.Voice
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.VATNumber) {
		toSerialize["vatNumber"] = o.VATNumber
	}
	if !isNil(o.Coc) {
		toSerialize["coc"] = o.Coc
	}
	toSerialize["active"] = o.Active
	toSerialize["createdDate"] = o.CreatedDate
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

func (o *Customer) UnmarshalJSON(data []byte) (err error) {
	varCustomer := _Customer{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCustomer)

	if err != nil {
		return err
	}

	*o = Customer(varCustomer)

	return err
}
