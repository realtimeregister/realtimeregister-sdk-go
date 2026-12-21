// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateBrandCommand Command to update a customer's brand.
type UpdateBrandCommand struct {
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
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
	// The email address of the brand
	Email *string `json:"email,omitempty"`
	// The contact email address shown to end users
	ContactEmail *string `json:"contactEmail,omitempty"`
	// The reply-to email address used in brand emails
	ReplyToEmail *string `json:"replyToEmail,omitempty"`
	// The contact url shown to end users
	ContactURL *string `json:"contactUrl,omitempty"`
	// The website url of the brand
	URL *string `json:"url,omitempty"`
	// The telephone number
	Voice *string `json:"voice,omitempty"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The handle of the contact used for privacy protection
	PrivacyContact *string `json:"privacyContact,omitempty"`
	// The locale used for the brand templates
	Locale *string `json:"locale,omitempty"`
	// The handle of the contact used for abuse reports
	AbuseContact *string `json:"abuseContact,omitempty"`
	// Whether or not optional terms are hidden in the brand templates
	HideOptionalTerms *bool `json:"hideOptionalTerms,omitempty"`
}

// NewUpdateBrandCommand returns a UpdateBrandCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateBrandCommand() *UpdateBrandCommand {
	this := UpdateBrandCommand{}
	return &this
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *UpdateBrandCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// SetAddressLine sets the AddressLine field.
func (o *UpdateBrandCommand) SetAddressLine(v []string) {
	o.AddressLine = v
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// SetPostalCode sets the PostalCode field.
func (o *UpdateBrandCommand) SetPostalCode(v string) {
	o.PostalCode = &v
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// SetCity sets the City field.
func (o *UpdateBrandCommand) SetCity(v string) {
	o.City = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *UpdateBrandCommand) SetState(v string) {
	o.State = &v
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// SetCountry sets the Country field.
func (o *UpdateBrandCommand) SetCountry(v string) {
	o.Country = &v
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// SetEmail sets the Email field.
func (o *UpdateBrandCommand) SetEmail(v string) {
	o.Email = &v
}

// GetContactEmail returns the ContactEmail field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetContactEmail() string {
	if o == nil || isNil(o.ContactEmail) {
		var ret string
		return ret
	}
	return *o.ContactEmail
}

// SetContactEmail sets the ContactEmail field.
func (o *UpdateBrandCommand) SetContactEmail(v string) {
	o.ContactEmail = &v
}

// GetReplyToEmail returns the ReplyToEmail field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetReplyToEmail() string {
	if o == nil || isNil(o.ReplyToEmail) {
		var ret string
		return ret
	}
	return *o.ReplyToEmail
}

// SetReplyToEmail sets the ReplyToEmail field.
func (o *UpdateBrandCommand) SetReplyToEmail(v string) {
	o.ReplyToEmail = &v
}

// GetContactURL returns the ContactURL field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetContactURL() string {
	if o == nil || isNil(o.ContactURL) {
		var ret string
		return ret
	}
	return *o.ContactURL
}

// SetContactURL sets the ContactURL field.
func (o *UpdateBrandCommand) SetContactURL(v string) {
	o.ContactURL = &v
}

// GetURL returns the URL field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetURL() string {
	if o == nil || isNil(o.URL) {
		var ret string
		return ret
	}
	return *o.URL
}

// SetURL sets the URL field.
func (o *UpdateBrandCommand) SetURL(v string) {
	o.URL = &v
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// SetVoice sets the Voice field.
func (o *UpdateBrandCommand) SetVoice(v string) {
	o.Voice = &v
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// SetFax sets the Fax field.
func (o *UpdateBrandCommand) SetFax(v string) {
	o.Fax = &v
}

// GetPrivacyContact returns the PrivacyContact field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetPrivacyContact() string {
	if o == nil || isNil(o.PrivacyContact) {
		var ret string
		return ret
	}
	return *o.PrivacyContact
}

// SetPrivacyContact sets the PrivacyContact field.
func (o *UpdateBrandCommand) SetPrivacyContact(v string) {
	o.PrivacyContact = &v
}

// GetLocale returns the Locale field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetLocale() string {
	if o == nil || isNil(o.Locale) {
		var ret string
		return ret
	}
	return *o.Locale
}

// SetLocale sets the Locale field.
func (o *UpdateBrandCommand) SetLocale(v string) {
	o.Locale = &v
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// SetAbuseContact sets the AbuseContact field.
func (o *UpdateBrandCommand) SetAbuseContact(v string) {
	o.AbuseContact = &v
}

// GetHideOptionalTerms returns the HideOptionalTerms field value if set, zero value otherwise.
func (o *UpdateBrandCommand) GetHideOptionalTerms() bool {
	if o == nil || isNil(o.HideOptionalTerms) {
		var ret bool
		return ret
	}
	return *o.HideOptionalTerms
}

// SetHideOptionalTerms sets the HideOptionalTerms field.
func (o *UpdateBrandCommand) SetHideOptionalTerms(v bool) {
	o.HideOptionalTerms = &v
}

func (o UpdateBrandCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateBrandCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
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
	if !isNil(o.ContactEmail) {
		toSerialize["contactEmail"] = o.ContactEmail
	}
	if !isNil(o.ReplyToEmail) {
		toSerialize["replyToEmail"] = o.ReplyToEmail
	}
	if !isNil(o.ContactURL) {
		toSerialize["contactUrl"] = o.ContactURL
	}
	if !isNil(o.URL) {
		toSerialize["url"] = o.URL
	}
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.PrivacyContact) {
		toSerialize["privacyContact"] = o.PrivacyContact
	}
	if !isNil(o.Locale) {
		toSerialize["locale"] = o.Locale
	}
	if !isNil(o.AbuseContact) {
		toSerialize["abuseContact"] = o.AbuseContact
	}
	if !isNil(o.HideOptionalTerms) {
		toSerialize["hideOptionalTerms"] = o.HideOptionalTerms
	}
	return toSerialize, nil
}
